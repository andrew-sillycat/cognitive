<template>
  <section class="entity-workbench-page">
    <main class="workbench-main">
      <OntologyDefinitionPath :current="`Object Types · ${entityHeader.alias || entityType}`" />
      <div class="topline">
        <a class="back-link" href="#" @click.prevent="router.push({ name: 'CognitiveBusinessMap', query: { page: 'entities' } })">← 返回 Object Types</a>
        <div class="top-actions">
          <button class="plain-button" type="button" @click="openDesign()">管理草稿</button>
          <button class="plain-button" type="button" @click="router.push({ name: 'CognitiveObjectExplorer', query: { type: entityType } })">浏览对象实例 ↗</button>
          <button class="plain-button primary" type="button" @click="setSection('release')">发布检查</button>
        </div>
      </div>

      <header class="entity-header">

        <div class="title-line">
          <h1>{{ entityHeader.alias || entityType }} <code>{{ entityHeader.name || entityType }}</code></h1>
          <span class="revision-pill">{{ revisionLabel }}</span>
        </div>
        <p class="entity-description">{{ entityHeader.description || '对象定义正在等待 Repository 返回业务边界与公开契约。' }}</p>
        <div class="semantic-row">
          <span class="semantic-label">别名</span>
          <template v-if="editingSynonyms">
            <div class="semantic-editor">
              <span v-for="(synonym, index) in entitySynonyms" :key="`${synonym}-${index}`" class="semantic-tag">{{ synonym }}<button type="button" @click="removeSynonym(index)">×</button></span>
              <input v-model="synonymDraft" placeholder="输入后回车添加" @keydown.enter.prevent="addSynonym">
            </div>
            <button class="text-button" type="button" :disabled="savingSynonyms" @click="saveSynonyms">保存</button>
            <button class="text-button muted" type="button" @click="cancelSynonyms">取消</button>
          </template>
          <template v-else>
            <div class="semantic-display"><span v-for="synonym in entitySynonyms" :key="synonym" class="semantic-tag readonly">{{ synonym }}</span><span v-if="!entitySynonyms.length" class="empty-copy">暂无别名</span></div>
            <button class="text-button" type="button" @click="startSynonyms">编辑</button>
          </template>
        </div>
        <div class="meta-grid">
          <div><span>对象引用</span><code>object://{{ entityType }}</code></div>
          <div><span>所属领域</span><b>{{ entityHeader.domain || '未声明' }}</b></div>
          <div><span>语义 Owner</span><b>{{ entityHeader.owner || '未声明' }}</b></div>
          <div><span>生命周期</span><b class="good">{{ entityHeader.lifecycle || 'Experimental' }}</b></div>
          <div><span>属性</span><b>{{ featureRows.length }}</b></div>
        </div>
      </header>

      <div ref="capabilityHost" class="object-capabilities-host"></div>
      <div id="objectSchemaPanel" v-show="capabilityTab === 'schema'" role="tabpanel" aria-labelledby="oc-tab-schema">
      <select class="mobile-section-select" :value="activeSection" aria-label="对象定义工作区" @change="setSection(($event.target as HTMLSelectElement).value as SectionKey)">
        <option v-for="section in sections" :key="section.key" :value="section.key">{{ section.index }} {{ section.label }}</option>
      </select>

      <div class="definition-layout">
        <nav class="section-rail" aria-label="对象定义工作区">
          <div class="rail-label">定义顺序</div>
          <button v-for="section in sections" :key="section.key" type="button" :class="['section-link', { active: activeSection === section.key }]" @click="setSection(section.key)">
            <span class="section-index">{{ section.index }}</span><span>{{ section.label }}</span><i :class="['section-dot', { warn: section.warn }]" />
          </button>
        </nav>

        <section class="workbench-surface">
          <header class="stage-head">
            <div><div class="stage-kicker">{{ activeStage.index }} · {{ activeStage.english }}</div><h2>{{ activeStage.label }}</h2><p>{{ activeStage.description }}</p></div>
            <div class="stage-actions">
              <button v-if="activeSection === 'boundary'" class="plain-button" type="button" @click="openDesign('edit')">在草稿中编辑</button>
              <template v-if="activeSection === 'features'">
                <button class="plain-button" type="button" @click="featureModalVisible = true">高级属性预览</button>
                <button class="plain-button primary" type="button" @click="openDesign('property')">＋ 新增属性</button>
              </template>
              <button v-if="activeSection === 'relations'" class="plain-button primary" type="button" @click="openDesign('relation')">＋ 新建关系</button>
              <button v-if="activeSection === 'bindings' || activeSection === 'views'" class="plain-button" type="button" @click="message.info('已创建本地草稿，正式保存需要对应 Repository 接口')">＋ 新增{{ activeSection === 'bindings' ? '绑定' : '视图' }}</button>
              <button v-if="activeSection === 'release'" class="plain-button" type="button" @click="runChecks">重新检查</button>
              <button v-if="nextSection" class="plain-button primary" type="button" @click="setSection(nextSection)">下一步</button>
            </div>
          </header>

          <section v-if="activeSection === 'relations'" class="stage-body">
            <div ref="relationsHost"></div>
            <ListPagination v-bind="relationPage.controls" label="对象关系分页" />
          </section>
          <section v-else-if="activeSection === 'boundary'" class="stage-body">
            <div class="section-block">
              <div class="section-title"><div><h3>业务定义</h3><p>稳定说明对象代表什么、由谁治理，以及何时开始和结束。</p></div><span class="status-tag good">EntityTypeDef</span></div>
              <div class="field-grid">
                <label class="field full"><span>业务边界</span><textarea :value="boundary.description" rows="3" readonly /></label>
                <label class="field"><span>语义 Owner</span><input :value="boundary.owner" readonly></label>
                <label class="field"><span>生命周期</span><input :value="boundary.lifecycle" readonly></label>
                <label class="field full"><span>公开契约</span><input :value="boundary.publicContract" readonly><small>跨领域消费者只依赖公开契约，不复制整个对象定义。</small></label>
              </div>
            </div>
            <div class="section-block">
              <div class="section-title"><div><h3>业务自治判断</h3><p>独立身份、生命周期、权限与行动决定是否建成对象；存储位置和数据量不参与判断。</p></div><span class="status-tag" :class="autonomyCount >= 2 ? 'good' : 'warn'">{{ autonomyCount }} / 4 成立</span></div>
              <div class="autonomy-list">
                <label v-for="item in autonomyItems" :key="item.key" class="autonomy-row"><input v-model="autonomy[item.key]" type="checkbox"><span><b>{{ item.label }}</b><small>{{ item.description }}</small></span><em>对象依据</em></label>
              </div>
            </div>
            <div class="section-block">
              <div class="section-title"><div><h3>拆分判断</h3><p>按业务自治拆分，不按数据库、文件类型或数据量拆分。</p></div></div>
              <div class="table-scroll"><table class="contract-table"><thead><tr><th>候选内容</th><th>建模结论</th><th>判断依据</th><th>归属</th></tr></thead><tbody>
                <tr><td><b>{{ entityHeader.alias || entityType }}</b></td><td><span class="status-tag good">独立对象</span></td><td>有身份、生命周期、权限和行动</td><td><code>object://{{ entityType }}</code></td></tr>
                <tr><td><b>事件流 / 遥测</b></td><td><span class="status-tag info">流式属性</span></td><td>描述对象随时间变化，无独立身份</td><td>属性定义</td></tr>
                <tr><td><b>反馈记录</b></td><td><span class="status-tag good">独立对象</span></td><td>可独立提交、审阅并保留审计</td><td>关系定义</td></tr>
                <tr><td><b>文档与媒体</b></td><td><span class="status-tag info">联邦属性</span></td><td>通过对象身份引用，不复制正文</td><td>联邦绑定</td></tr>
              </tbody></table></div>
            </div>
            <div class="decision"><span>✓</span><p><b>边界结论：</b>对象统一身份、语义和访问契约；结构化事实、事件流和证据材料不因存储不同而拆成技术实体。</p></div>
          </section>

          <section v-else-if="activeSection === 'identity'" class="stage-body">
            <div class="section-block" data-contract="EntityTypeDef.identity_fields[]">
              <div class="section-title"><div><h3>身份字段集合</h3><p>主身份负责规范引用，来源身份负责跨系统归并；错误合并必须可追溯、可撤销。</p></div><button class="text-button" type="button" @click="message.info('来源身份草稿已创建')">＋ 来源身份</button></div>
              <div class="table-scroll"><table class="contract-table"><thead><tr><th>身份</th><th>字段组合</th><th>作用域</th><th>解析方式</th><th>稳定性</th><th>状态</th></tr></thead><tbody>
                <tr v-for="identity in identityPage.items" :key="identity.name + identity.fields"><td><b>{{ identity.name }}</b><span v-if="identity.primary" class="status-tag good compact">Primary</span></td><td><code>{{ identity.fields }}</code></td><td>{{ identity.scope }}</td><td>{{ identity.resolution }}</td><td>{{ identity.stability }}</td><td><span class="status-tag good">有效</span></td></tr>
                <tr v-if="!identityRows.length"><td colspan="6" class="empty-cell">Repository 尚未返回 identity_fields</td></tr>
              </tbody></table></div>
              <ListPagination v-bind="identityPage.controls" label="身份字段分页" />
            </div>
            <div class="section-block"><div class="section-title"><div><h3>实体解析策略</h3><p>低置信度记录保持未合并，人工裁决不会覆盖原始来源标识。</p></div></div><div class="policy-grid"><div><span>默认冲突策略</span><b>人工复核 <code>human_review</code></b></div><div><span>自动合并条件</span><b>精确身份一致且来源可信</b></div><div><span>消歧记录</span><b>依据、置信度、操作者、时间</b></div></div></div>
            <div class="section-block"><div class="decision"><span>✓</span><p><b>身份门禁通过：</b>主身份属性必须为 <code>inline + one + static</code>；外部绑定只能通过 <code>object_id_field</code> 对齐。</p></div></div>
          </section>

          <section v-else-if="activeSection === 'features'" class="stage-body">
            <div class="feature-toolbar"><input v-model="featureSearch" placeholder="搜索属性名称或 key"><div class="segments"><button v-for="filter in featureFilters" :key="filter.key" type="button" :class="{ active: featureFilter === filter.key }" @click="featureFilter = filter.key">{{ filter.label }}</button></div><span>{{ filteredFeatures.length }} 项属性</span></div>
            <div class="table-scroll"><table class="feature-table"><thead><tr><th>属性</th><th>类型与模态</th><th>基数与时态</th><th>承载与绑定</th><th>用途</th><th>供给</th><th></th></tr></thead><tbody>
              <tr v-for="feature in featurePage.items" :key="feature.key" :class="{ selected: selectedFeature === feature }" @click="selectedFeature = feature"><td><b>{{ feature.label }}</b><code>{{ feature.key }}</code></td><td><span class="status-tag">{{ feature.type }}</span><span class="status-tag info">{{ feature.modality }}</span></td><td>{{ feature.cardinality }} · {{ feature.temporality }}</td><td><span class="status-tag" :class="feature.carrier === 'inline' ? 'good' : 'info'">{{ feature.carrierLabel }}</span><code v-if="feature.bindingRef" class="binding-ref">{{ feature.bindingRef }}</code></td><td>{{ feature.usage || '—' }}</td><td><span class="status-tag" :class="feature.supply === 'derived' ? 'warn' : ''">{{ feature.supply }}</span></td><td><button class="row-action" type="button" title="查看属性" @click.stop="selectedFeature = feature">›</button></td></tr>
              <tr v-if="!filteredFeatures.length"><td colspan="7" class="empty-cell">没有匹配的属性</td></tr>
            </tbody></table></div>
            <ListPagination v-bind="featurePage.controls" label="对象属性分页" />
            <div class="table-note"><b>属性 ≠ 字段：</b>属性定义语义与取得契约。界面用“属性”，运行时发布为 <code>FeatureDef</code>。</div>
            <div v-if="selectedFeature" class="feature-inspector"><div><b>{{ selectedFeature.label }}</b><code>{{ selectedFeature.key }}</code><p>{{ selectedFeature.description || '暂无业务定义' }}</p></div><button class="text-button" type="button" @click="selectedFeature = null">关闭</button></div>
          </section>

          <section v-else-if="activeSection === 'bindings'" class="stage-body">
            <div class="binding-layout">
              <div class="binding-list">
                <button v-for="binding in bindingPage.items" :key="binding.key" type="button" :class="['binding-row', { active: selectedBinding?.key === binding.key }]" @click="selectedBinding = binding"><span><b>{{ binding.label }}</b><code>{{ binding.key }}</code></span><span><code>{{ binding.connector }}</code></span><span>{{ binding.freshness }}</span><span :class="['status-tag', binding.status === '已声明' ? 'good' : 'warn']">{{ binding.status }}</span></button>
                <div v-if="!bindings.length" class="empty-cell">Repository 尚未返回绑定</div>
                <ListPagination v-bind="bindingPage.controls" label="联邦绑定分页" />
              </div>
              <aside class="binding-inspector"><h3>{{ selectedBinding?.label || '选择联邦绑定' }}</h3><p>{{ selectedBinding?.description || '绑定回答“去哪里、怎样取”；真实地址和密钥由运行环境解析。' }}</p><dl><div><dt>Binding Ref</dt><dd><code>{{ selectedBinding?.key || '—' }}</code></dd></div><div><dt>Connector Ref</dt><dd><code>{{ selectedBinding?.connector || '—' }}</code></dd></div><div><dt>逻辑定位</dt><dd><code>{{ selectedBinding?.locator || '未声明' }}</code></dd></div><div><dt>查询能力</dt><dd><span v-for="capability in (selectedBinding?.capabilities || [])" :key="capability" class="status-tag info compact">{{ capability }}</span><span v-if="!(selectedBinding?.capabilities || []).length" class="empty-copy">未声明</span></dd></div><div><dt>凭据</dt><dd>由运行环境解析 · 不进入 Schema</dd></div></dl></aside></div>
            <div class="query-plan"><div class="section-title"><div><h3>查询计划演练</h3><p>本体声明身份、时间、权限和源端能力，查询引擎据此下推过滤与聚合。</p></div><button class="text-button" type="button" @click="message.success('联邦查询计划已重新生成')">重新生成</button></div><div class="question">跨源问题：窗口内进度异常且当前风险较高的对象，并返回相关证据。</div><div class="plan-steps"><div v-for="(step, index) in querySteps" :key="step.title"><span>0{{ index + 1 }}</span><b>{{ step.title }}</b><small>{{ step.description }}</small></div></div></div>
          </section>

          <section v-else-if="activeSection === 'views'" class="stage-body"><div class="section-block"><div class="view-list"><div class="view-row header"><span>视图</span><span>角色与任务</span><span>属性集合</span><span>完整性</span><span>状态</span></div><div v-for="view in viewPage.items" :key="view.key" class="view-row"><span><b>{{ view.label }}</b><code>{{ view.key }}</code><small v-if="view.description">{{ view.description }}</small></span><span>{{ view.audience }}</span><div class="chips"><span v-for="key in view.features" :key="key">{{ key }}</span><span v-if="!view.features.length">未声明</span></div><span>{{ view.completeness }}</span><span class="status-tag" :class="view.status === '已声明' ? 'good' : 'warn'">{{ view.status }}</span></div><div v-if="!objectViews.length" class="empty-cell">本体尚未声明 ObjectViewDef</div></div>
            <ListPagination v-bind="viewPage.controls" label="对象视图分页" />
          </div><div class="section-block"><div class="principles"><div><b>同一身份</b><small>所有视图都继承主身份。</small></div><div><b>任务完整性</b><small>明确允许部分返回或必须完整。</small></div><div><b>权限先行</b><small>授权在联邦取数前进入计划。</small></div></div></div></section>

          <section v-else-if="activeSection === 'projections'" class="stage-body"><div class="section-block"><div class="section-title"><div><h3>属性 × 消费目标</h3><p>图、搜索、时序、对象和向量都是可重建的用途副本。</p></div><span :class="['status-tag', graphProjectionReady ? 'good' : 'warn']">{{ graphProjectionReady ? '图谱门禁通过' : '图谱投影待处理' }}</span></div><div class="table-scroll"><table class="projection-table"><thead><tr><th>属性</th><th v-for="target in projectionTargets" :key="target">{{ target }}</th></tr></thead><tbody><tr v-for="projection in projectionPage.items" :key="projection.key"><td><b>{{ projection.label }}</b><code>{{ projection.key }}</code></td><td v-for="target in projectionTargets" :key="target" :class="projection.values[target] ? 'on' : 'off'">{{ projection.values[target] || '—' }}</td></tr><tr v-if="!projections.length"><td colspan="6" class="empty-cell">本体尚未声明消费投影</td></tr></tbody></table></div>
            <ListPagination v-bind="projectionPage.controls" label="消费投影分页" />
          </div><div class="section-block"><div class="graph-policy"><div><h3>图谱准入策略</h3><p>只进入稳定身份、关系、当前摘要和经确认的物化事实；原始事件点、正文、媒体和向量不直接入图。</p><ul><li>源端先过滤，图谱只保留导航与判断所需路标。</li><li>摘要携带时间、来源与证据引用。</li><li>外部属性必须先派生或物化，再进入图投影。</li></ul></div><code class="graph-sample">{{ graphProjection }}</code></div></div></section>

          <section v-else class="stage-body"><div class="release-grid"><div class="check-list"><div v-for="check in releaseChecks" :key="check.label" class="check-row"><span :class="['check-icon', { warn: check.warn }]">{{ check.warn ? '!' : '✓' }}</span><div><b>{{ check.label }}</b><small>{{ check.detail }}</small></div><span :class="['status-tag', check.warn ? 'warn' : 'good']">{{ check.warn ? '待处理' : '通过' }}</span></div></div><aside class="release-summary"><div class="score"><b>{{ readinessScore }}</b><span>/ 100</span></div><p>当前修订可保存和评审；授权门禁闭合后才能发布。</p><dl><div><dt>草稿</dt><dd>{{ revisionLabel }}</dd></div><div><dt>线上版本</dt><dd>上一已发布版本</dd></div><div><dt>兼容性</dt><dd>向后兼容</dd></div><div><dt>阻断项</dt><dd class="warn-text">{{ releaseChecks.filter(check => check.warn).length }} 项</dd></div></dl><button class="plain-button" type="button" @click="submitRelease">提交审核</button></aside></div><div class="section-block"><div class="section-title"><div><h3>外部定义引用</h3><p>关系、逻辑与行动在各自定义功能中维护；这里仅展示不可变引用和影响。</p></div></div><div class="dependency-links"><button type="button" @click="router.push({ name: 'CognitiveBusinessMap', query: { page: 'relations' } })">关系定义 · {{ relationCount }} 个引用 ↗</button><button type="button" @click="router.push({ name: 'CognitiveBusinessMap', query: { page: 'logic' } })">逻辑定义 · {{ logicCount }} 个引用 ↗</button><button type="button" @click="router.push({ name: 'CognitiveBusinessMap', query: { page: 'actions' } })">行动定义 · {{ actionCount }} 个引用 ↗</button><button type="button" @click="router.push({ name: 'CognitivePermissionGovernance', query: { object_type: entityType } })">权限治理 · 1 项待办 ↗</button></div></div></section>
        </section>
      </div>
      </div>
    </main>

    <n-modal v-model:show="featureModalVisible" preset="card" title="高级属性预览 · 仅当前页面有效" style="width: 680px">
      <div class="modal-grid">
        <label><span>属性名称 *</span><n-input v-model:value="newFeature.label" placeholder="如 风险等级" /></label>
        <label><span>属性 key *</span><n-input v-model:value="newFeature.key" placeholder="risk_level" /></label>
        <label class="full"><span>业务定义 *</span><n-input v-model:value="newFeature.description" type="textarea" :autosize="{ minRows: 3 }" placeholder="说明它表达的事实与业务口径" /></label>
        <label><span>值类型</span><n-select v-model:value="newFeature.type" :options="typeOptions" /></label>
        <label><span>模态</span><n-select v-model:value="newFeature.modality" :options="modalityOptions" /></label>
        <label><span>基数</span><n-select v-model:value="newFeature.cardinality" :options="cardinalityOptions" /></label>
        <label><span>时态</span><n-select v-model:value="newFeature.temporality" :options="temporalityOptions" /></label>
        <label><span>承载方式</span><n-select v-model:value="newFeature.carrier" :options="carrierOptions" /></label>
        <label><span>供给方式</span><n-select v-model:value="newFeature.supply" :options="supplyOptions" /></label>
        <label v-if="newFeature.carrier !== 'inline'" class="full"><span>Binding Ref *</span><n-select v-model:value="newFeature.bindingRef" :options="bindingOptions" placeholder="选择逻辑绑定" /></label>
        <div class="full projection-checks"><span>消费用途</span><label v-for="target in projectionTargets" :key="target"><input v-model="newFeature.projections" type="checkbox" :value="target">{{ target }}</label></div>
      </div>
      <template #footer><div class="modal-actions"><n-button @click="featureModalVisible = false">取消</n-button><n-button type="primary" @click="saveNewFeature">在本页预览</n-button></div></template>
    </n-modal>
  </section>
</template>

<script setup lang="ts">
import { NButton, NInput, NModal, NSelect, useMessage } from 'naive-ui'
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getBindings, getEntityWorkbenchProjection, updateEntityTypeSemantics } from '../api/businessMap.api'
import { ServiceStateEnum, FeatureModalityEnum, FeatureCarrierEnum, FeatureCardinalityEnum, FeatureTemporalityModeEnum, FeatureSupplyKindEnum } from '../types'
import type { EntityWorkbenchProjectionContract, SourceBindingContract, WorkbenchAttrContract, WorkbenchObjectViewContract, WorkbenchProjectionFeatureContract, WorkbenchStorageBindingContract } from '../types'
import { cognitiveFetch } from '../api/cognitiveFetch'
import { groupScope } from '../api/groups.api'
import ListPagination from '../components/ListPagination.vue'
import { useLocalList } from '../composables/useLocalList'
import { cardinalityLabel as relationCardinalityLabel } from '../composables/relationDesign'
import OntologyDefinitionPath from '../components/OntologyDefinitionPath.vue'

type SectionKey = 'boundary' | 'identity' | 'features' | 'relations' | 'bindings' | 'views' | 'projections' | 'release'
type AutonomyKey = 'identity' | 'lifecycle' | 'governance' | 'behavior'
interface FeatureRow { key: string; label: string; type: string; modality: string; cardinality: string; temporality: string; carrier: 'inline' | 'ref' | 'query' | 'unknown'; carrierLabel: string; bindingRef: string; usage: string; supply: string; description: string; source: string; identity: boolean; projections: WorkbenchProjectionFeatureContract[] }
interface BindingRow { key: string; label: string; feature: string; connector: string; locator: string; freshness: string; capabilities: string[]; description: string; status: string }
interface ObjectViewRow { key: string; label: string; audience: string; features: string[]; completeness: string; status: string; description: string }
interface IdentityRow { name: string; fields: string; scope: string; resolution: string; stability: string; primary: boolean }

const router = useRouter()
const route = useRoute()
const message = useMessage()
const entityType = computed(() => String(route.params.entityType || ''))
const sections: Array<{ key: SectionKey; index: string; label: string; english: string; description: string; warn?: boolean }> = [
  { key: 'boundary', index: '01', label: '对象边界', english: 'BUSINESS BOUNDARY', description: '先确认对象为什么需要独立身份，再决定哪些内容属于属性，哪些内容应成为独立对象。' },
  { key: 'identity', index: '02', label: '身份契约', english: 'IDENTITY CONTRACT', description: '主身份负责稳定引用，来源身份负责跨系统归并；错误合并必须可追溯、可撤销。' },
  { key: 'features', index: '03', label: 'Properties', english: 'PROPERTIES', description: '界面称“属性”，发布契约按 FeatureDef 表达模态、基数、时态、承载、供给和用途。' },
  { key: 'relations', index: '↗', label: 'Link Types', english: 'SCHEMA LINKS', description: '查看连接当前对象的关系声明。' },
  { key: 'bindings', index: '04', label: '联邦绑定', english: 'FEDERATED BINDINGS', description: '绑定回答去哪里、怎样取；真实地址和密钥由运行环境解析。' },
  { key: 'views', index: '05', label: '对象视图', english: 'OBJECT VIEWS', description: '按角色和任务选择属性，并声明部分返回或必须完整的查询要求。', warn: true },
  { key: 'projections', index: '06', label: '消费投影', english: 'CONSUMER PROJECTIONS', description: '图、搜索、时序、对象和向量都是面向用途的可重建副本。' },
  { key: 'release', index: '07', label: '发布检查', english: 'RELEASE GATE', description: '冻结对象契约为不可变 Schema Revision，检查身份、绑定、权限、投影和兼容性。', warn: true }
]
const activeSection = ref<SectionKey>((route.query.section as SectionKey) || 'boundary')
const activeStage = computed(() => sections.find(section => section.key === activeSection.value) ?? sections[0]!)
const nextSection = computed<SectionKey | null>(() => { const index = sections.findIndex(section => section.key === activeSection.value); return sections[index + 1]?.key || null })
const revisionLabel = computed(() => route.query.schema_revision ? String(route.query.schema_revision) : '当前草稿')

const entityHeader = reactive({ name: '', alias: '', description: '', domain: '', owner: '', lifecycle: 'Experimental' })
const entitySynonyms = ref<string[]>([])
const synonymSnapshot = ref<string[]>([])
const synonymDraft = ref('')
const editingSynonyms = ref(false)
const savingSynonyms = ref(false)
const boundary = reactive({ description: '', owner: '', lifecycle: 'Experimental', publicContract: '' })
const autonomy = reactive<Record<AutonomyKey, boolean>>({ identity: true, lifecycle: true, governance: true, behavior: true })
const autonomyItems: Array<{ key: AutonomyKey; label: string; description: string }> = [
  { key: 'identity', label: '有独立业务身份', description: '会被跨系统或跨流程稳定引用。' },
  { key: 'lifecycle', label: '有独立生命周期', description: '创建、变更和失效可独立发生。' },
  { key: 'governance', label: '需要独立权限或审计', description: '有自己的可见范围、责任人与审计记录。' },
  { key: 'behavior', label: '会独立参与关系或行动', description: '能被关联、认领、审批或执行行动。' }
]
const autonomyCount = computed(() => Object.values(autonomy).filter(Boolean).length)

const featureRows = ref<FeatureRow[]>([])
const featureSearch = ref('')
const featureFilter = ref('all')
const featureFilters = [{ key: 'all', label: '全部' }, { key: 'core', label: '核心' }, { key: 'external', label: '外部取得' }, { key: 'derived', label: '派生' }]
const selectedFeature = ref<FeatureRow | null>(null)
const filteredFeatures = computed(() => featureRows.value.filter(feature => {
  const query = featureSearch.value.trim().toLowerCase()
  const matchesQuery = !query || `${feature.label} ${feature.key}`.toLowerCase().includes(query)
  const kind = feature.supply === 'derived' ? 'derived' : feature.carrier === 'inline' ? 'core' : 'external'
  return matchesQuery && (featureFilter.value === 'all' || featureFilter.value === kind)
}))

const bindings = ref<BindingRow[]>([])
const selectedBinding = ref<BindingRow | null>(null)
const declaredStorageBindings = ref<WorkbenchStorageBindingContract[]>([])
const objectViews = ref<ObjectViewRow[]>([])
const projectionTargets = ['图谱', '搜索', '对象存储', '时序', '向量']
const projectionTargetLabels: Record<string, string> = { graph: '图谱', search: '搜索', object: '对象存储', timeseries: '时序', vector: '向量' }
const projectionTargetKeys: Record<string, string> = { 图谱: 'graph', 搜索: 'search', 对象存储: 'object', 时序: 'timeseries', 向量: 'vector' }
const projections = computed(() => featureRows.value.map(feature => ({ key: feature.key, label: feature.label, values: feature.projections.reduce<Record<string, string>>((result, projection) => { const target = projectionTargetLabels[projection.target] || projection.target; result[target] = projection.mode || '已声明'; return result }, {}) })))
const graphProjection = computed(() => {
  const graphFeatures = featureRows.value.flatMap(feature => feature.projections.filter(projection => projection.target === 'graph').map(projection => ({ feature, projection })))
  if (!graphFeatures.length) return '未声明图谱投影'
  const lines = graphFeatures.map(({ feature, projection }) => `  ${feature.key}: ${projection.mode || '已声明'}`)
  return `${entityType.value} {\n${lines.join('\n')}\n}`
})
const querySteps = [
  { title: '权限裁剪', description: '确定当前角色可访问的对象和属性。' },
  { title: '身份注册表', description: '取得主身份与当前摘要。' },
  { title: '源端过滤', description: '把窗口和聚合下推到专用源。' },
  { title: '身份求交', description: '只为命中对象解析证据引用。' },
  { title: '合并返回', description: '附来源、更新时间和完整性状态。' }
]
const identityRows = ref<IdentityRow[]>([])
const workbenchContext = () => [entityType.value, route.query.scope, route.query.workspace_id]
const identityPage = useLocalList(() => identityRows.value, workbenchContext)
const featurePage = useLocalList(() => filteredFeatures.value, () => [...workbenchContext(), featureSearch.value, featureFilter.value])
const bindingPage = useLocalList(() => bindings.value, workbenchContext)
const viewPage = useLocalList(() => objectViews.value, workbenchContext)
const projectionPage = useLocalList(() => projections.value, workbenchContext)
watch(() => featurePage.items, rows => {
  if (selectedFeature.value && !rows.includes(selectedFeature.value)) selectedFeature.value = null
})
watch(() => bindingPage.items, rows => {
  if (!selectedBinding.value || !rows.includes(selectedBinding.value)) selectedBinding.value = rows[0] ?? null
})

const releaseChecks = computed(() => {
  const identityKeys = identityRows.value.filter(identity => identity.primary).flatMap(identity => identity.fields.split(',').map(field => field.trim()).filter(Boolean))
  const identityFeatures = identityKeys.map(key => featureRows.value.find(feature => feature.key === key)).filter((feature): feature is FeatureRow => Boolean(feature))
  const identityReady = identityKeys.length > 0 && identityFeatures.length === identityKeys.length && identityFeatures.every(feature => feature.carrier === 'inline' && feature.cardinality === '单值' && ['静态', '当前值'].includes(feature.temporality))
  const externalFeatures = featureRows.value.filter(feature => feature.carrier === 'ref' || feature.carrier === 'query' || Boolean(feature.bindingRef))
  const knownBindingRefs = new Set(declaredStorageBindings.value.map(binding => binding.ref))
  const missingBinding = externalFeatures.filter(feature => !feature.bindingRef || !knownBindingRefs.has(feature.bindingRef))
  const unsafeGraphFeatures = featureRows.value.filter(feature => feature.projections.some(projection => projection.target === 'graph' && ['时序', '文本', '图片', '音频', '视频', '向量'].includes(feature.modality) && projection.mode === 'full_fact'))
  return [
    { label: '对象边界完整', detail: autonomyCount.value >= 2 ? '自治判断成立，未按存储拆分技术实体。' : '至少确认两项业务自治依据，才能发布对象边界。', warn: autonomyCount.value < 2 },
    { label: '主身份稳定', detail: identityReady ? '主身份是对象内单值属性，并具有静态或当前值时态。' : '主身份必须声明为 inline + 单值，并具有稳定时态。', warn: !identityReady },
    { label: '联邦绑定闭合', detail: externalFeatures.length === 0 ? '当前没有声明外部取得属性。' : missingBinding.length === 0 ? `${externalFeatures.length} 项外部属性均指向已声明 StorageBindingDef。` : `${missingBinding.length} 项外部属性缺少有效 StorageBindingDef。`, warn: missingBinding.length > 0 },
    { label: '对象视图已声明', detail: objectViews.value.length > 0 ? `${objectViews.value.length} 个对象视图已从本体投影。` : '尚未声明 ObjectViewDef，无法确认角色与任务的返回边界。', warn: objectViews.value.length === 0 },
    { label: '图谱投影合规', detail: unsafeGraphFeatures.length === 0 ? '图谱只接收稳定身份、关系和摘要投影。' : `${unsafeGraphFeatures.length} 项非结构化或时序属性被声明为 full_fact 入图。`, warn: unsafeGraphFeatures.length > 0 },
    { label: '属性级权限', detail: '权限治理尚未返回本对象的 Authorization Snapshot。', warn: true }
  ]
})
const readinessScore = computed(() => Math.max(0, 100 - releaseChecks.value.filter(check => check.warn).length * 14))
const graphProjectionReady = computed(() => !releaseChecks.value.find(check => check.label === '图谱投影合规')?.warn)
const relationCount = ref(0)
const logicCount = ref(0)
const actionCount = ref(0)
const featureModalVisible = ref(false)
const newFeature = reactive({ label: '', key: '', description: '', type: 'string', modality: 'structured', cardinality: 'optional', temporality: 'current', carrier: 'inline', supply: 'sourced', bindingRef: null as string | null, projections: [] as string[] })
// 枚举取值统一取自 types.ts 的 as const 枚举（对齐引擎 schema/types.go），此处只挂中文标签。
const MODALITY_LABELS: Record<string, string> = { structured: '结构化', text: '文本', image: '图片', audio: '音频', video: '视频', timeseries: '时序', vector: '向量' }
const CARDINALITY_LABELS: Record<string, string> = { one: '单值', optional: '可选', many: '多值' }
const TEMPORALITY_LABELS: Record<string, string> = { static: '静态', current: '当前值', valid_time: '有效期', bitemporal: '双时态', event_stream: '事件流' }
// carrier=值在哪里（inline 进语义层即事实；ref/query 只回钻）；supply=怎样读取/供给（与 carrier 正交）。
const CARRIER_LABELS: Record<string, string> = { inline: '对象内保存 (inline)', ref: '外部引用 (ref)', query: '按查询取得 (query)' }
const SUPPLY_LABELS: Record<string, string> = { declared: '人工声明 (declared)', sourced: '来源供给 (sourced)', derived: '系统派生 (derived)', relational: '关系投影 (relational)', stateful: '状态机 (stateful)', none: '缺口未接 (none)' }
const typeOptions = ['string', 'number', 'integer', 'boolean', 'datetime', 'asset_set'].map(value => ({ label: value, value }))
const modalityOptions = FeatureModalityEnum.map(value => ({ label: MODALITY_LABELS[value] || value, value }))
const cardinalityOptions = FeatureCardinalityEnum.map(value => ({ label: CARDINALITY_LABELS[value] || value, value }))
const temporalityOptions = FeatureTemporalityModeEnum.map(value => ({ label: TEMPORALITY_LABELS[value] || value, value }))
const carrierOptions = FeatureCarrierEnum.map(value => ({ label: CARRIER_LABELS[value] || value, value }))
const supplyOptions = FeatureSupplyKindEnum.map(value => ({ label: SUPPLY_LABELS[value] || value, value }))
const bindingOptions = computed(() => declaredStorageBindings.value.map(binding => ({ label: `${binding.ref} · ${binding.feature}`, value: binding.ref })))

function setSection(section: SectionKey) { capabilityTab.value='schema'; capabilityView?.setTab('schema',false); activeSection.value = sections.some(item => item.key === section) ? section : 'boundary'; void router.replace({ query: { ...route.query, tab:'schema', section: activeSection.value } }) }
function openDesign(action?: 'edit' | 'property' | 'relation') {
  void router.push({ name: 'CognitiveOntologyDesign', query: {
    ...groupScope(route.query), copilotEntity: entityType.value,
    edit: action === 'edit' ? 'entity' : undefined, add: action === 'edit' ? undefined : action
  } })
}
function runChecks() { message.success(`发布检查完成：${releaseChecks.value.filter(check => !check.warn).length} 项通过，${releaseChecks.value.filter(check => check.warn).length} 项待处理`) }
function submitRelease() { message.warning('证据审阅视图仍缺少属性级授权，暂不能提交审核') }
function startSynonyms() { synonymSnapshot.value = [...entitySynonyms.value]; editingSynonyms.value = true }
function cancelSynonyms() { entitySynonyms.value = [...synonymSnapshot.value]; synonymDraft.value = ''; editingSynonyms.value = false }
function addSynonym() { const value = synonymDraft.value.trim(); if (value && !entitySynonyms.value.includes(value)) entitySynonyms.value.push(value); synonymDraft.value = '' }
function removeSynonym(index: number) { entitySynonyms.value.splice(index, 1) }
async function saveSynonyms() { savingSynonyms.value = true; const result = await updateEntityTypeSemantics(entityType.value, { synonyms: entitySynonyms.value }); savingSynonyms.value = false; if (result.state === ServiceStateEnum.Ready) { editingSynonyms.value = false; message.success('对象别名已保存') } else message.error(result.message || '保存对象别名失败') }
function resetNewFeature() { Object.assign(newFeature, { label: '', key: '', description: '', type: 'string', modality: 'structured', cardinality: 'optional', temporality: 'current', carrier: 'inline', supply: 'sourced', bindingRef: null, projections: [] }) }
function saveNewFeature() {
  const key = newFeature.key.trim()
  if (!newFeature.label.trim() || !/^[a-z][a-z0-9_]*$/.test(key)) { message.warning('请填写属性名称，并使用 snake_case key'); return }
  if (featureRows.value.some(feature => feature.key === key)) { message.warning(`属性 key ${key} 已存在`); return }
  if (newFeature.carrier !== 'inline' && !newFeature.bindingRef) { message.warning('外部属性必须选择 Binding Ref'); return }
  const draftProjections = newFeature.projections.map(target => ({ target: projectionTargetKeys[target] || target, mode: target === '图谱' ? 'summary' : target === '时序' ? 'full_fact' : 'summary' }))
  featureRows.value.push({ key, label: newFeature.label.trim(), type: newFeature.type, modality: modalityLabel(newFeature.modality), cardinality: cardinalityLabel(newFeature.cardinality), temporality: temporalityLabel(newFeature.temporality), carrier: newFeature.carrier as FeatureRow['carrier'], carrierLabel: carrierLabel(newFeature.carrier), bindingRef: newFeature.bindingRef || '', usage: newFeature.projections.join(' · ') || '未声明', supply: newFeature.supply, description: newFeature.description.trim(), source: '本地草稿', identity: false, projections: draftProjections })
  featureModalVisible.value = false; resetNewFeature(); message.info(`属性 ${key} 仅在当前页面预览，尚未保存到本体草稿。`)
}
function modalityLabel(value?: string) { return modalityOptions.find(option => option.value === value)?.label || value || '未声明' }
function cardinalityLabel(value?: string) { return cardinalityOptions.find(option => option.value === value)?.label || value || '未声明' }
function temporalityLabel(value?: string | { mode?: string }) { const mode = typeof value === 'string' ? value : value?.mode; return temporalityOptions.find(option => option.value === mode)?.label || mode || '未声明' }
function carrierLabel(value?: string) { return carrierOptions.find(option => option.value === value)?.label || value || '未声明' }
function mapAttr(attr: WorkbenchAttrContract, group: { system?: { alias: string } | null }): FeatureRow {
  const carrier = attr.carrier === 'inline' || attr.carrier === 'ref' || attr.carrier === 'query' ? attr.carrier : 'unknown'
  const derived = attr.supply_kind === 'derived' || attr.supply_kind === 'compute'
  const projections = attr.projections || []
  const usage = attr.ai_usage || (projections.length ? projections.map(projection => projectionTargetLabels[projection.target] || projection.target).join(' · ') : attr.is_identity_field ? '身份 · 图谱' : '未声明')
  return { key: attr.attr.key, label: attr.attr.alias || attr.attr.key, type: attr.type || '未声明', modality: modalityLabel(attr.modality), cardinality: cardinalityLabel(attr.cardinality), temporality: temporalityLabel(attr.temporality), carrier, carrierLabel: carrierLabel(carrier), bindingRef: attr.binding_ref || '', usage, supply: derived ? 'derived' : attr.supply_kind || '未声明', description: attr.description || '', source: attr.source_attr ? `${attr.source_attr.alias} (${attr.source_attr.key})` : group.system?.alias || '未声明', identity: attr.is_identity_field, projections }
}
function mapStorageBinding(binding: WorkbenchStorageBindingContract): BindingRow {
  const locator = Object.entries(binding.locator || {}).map(([key, value]) => `${key}: ${value}`).join(', ')
  return { key: binding.ref, label: binding.feature || '联邦绑定', feature: binding.feature, connector: binding.connector_ref || '未声明', locator: locator || '未声明', freshness: binding.freshness || '未声明', capabilities: binding.capabilities || [], description: `通过 ${binding.connector_ref || '未声明 Connector'} 取得 ${binding.entity_type}.${binding.feature}。`, status: binding.connector_ref ? '已声明' : '待补充' }
}
function mapBinding(binding: SourceBindingContract): BindingRow { const fieldMap = binding.field_map || {}; return { key: binding.key, label: binding.descriptor.source_type || '兼容来源映射', feature: Object.values(fieldMap).join(', '), connector: binding.descriptor.connector_ref || '未声明', locator: Object.entries(fieldMap).map(([key, value]) => `${key}: ${value}`).join(', ') || '未声明', freshness: '按源声明', capabilities: ['filter', 'range'], description: `通过 ${binding.descriptor.connector_ref || '未声明 Connector'} 取得 ${binding.entity_type || entityType.value} 的来源映射。`, status: '兼容映射' } }
function mapObjectView(view: WorkbenchObjectViewContract, index: number): ObjectViewRow { const completeness = view.completeness === 'partial' ? '允许部分返回' : view.completeness === 'complete' ? '必须完整' : view.completeness || '未声明'; return { key: `${view.name || 'view'}-${index}`, label: view.name || '未命名视图', audience: view.audience || '未声明', features: view.features || [], completeness, status: view.audience && view.completeness ? '已声明' : '待补充', description: view.description || '' } }
function buildIdentityRows(identityFields: string[], groups: EntityWorkbenchProjectionContract['cognitions']): IdentityRow[] {
  const rows: IdentityRow[] = []
  if (identityFields.length) {
    rows.push({ name: '平台主身份', fields: identityFields.join(', '), scope: '全局', resolution: '精确唯一', stability: '不可变', primary: true })
  }
  const seen = new Set<string>()
  for (const group of groups) {
    const identityMap = group.identity_map || {}
    const entries = Object.entries(identityMap).sort(([left], [right]) => left.localeCompare(right))
    if (!entries.length) continue
    const signature = entries.map(([source, target]) => `${source}->${target}`).join('|')
    if (seen.has(signature)) continue
    seen.add(signature)
    const sourceLabel = group.system?.alias || group.system?.key || '来源系统'
    rows.push({ name: sourceLabel, fields: entries.map(([source, target]) => `${source} → ${target}`).join(', '), scope: '来源内', resolution: '映射后归并', stability: '可回溯', primary: false })
  }
  return rows
}
function lifecycleLabel(value?: string) { return value === 'active' ? 'Active' : value === 'deprecated' ? 'Deprecated' : value === 'experimental' ? 'Experimental' : value || '未声明' }
let workbenchLoad=0
async function loadWorkbench() {
  const request=++workbenchLoad
  const type = entityType.value
  if (!type) return
  identityRows.value = []
  featureRows.value = []
  bindings.value = []
  objectViews.value = []
  declaredStorageBindings.value = []
  const [projectionResult, bindingResult] = await Promise.all([getEntityWorkbenchProjection(type), getBindings(type)])
  if(request!==workbenchLoad||type!==entityType.value)return
  let projectedBindings: BindingRow[] = []
  if (projectionResult.state === ServiceStateEnum.Ready && projectionResult.data) {
    const projection = projectionResult.data
    entityHeader.name = projection.entity_type
    entityHeader.alias = projection.profile.alias || projection.entity_type
    entityHeader.description = projection.profile.description || ''
    entityHeader.domain = projection.profile.domain || ''
    entityHeader.lifecycle = lifecycleLabel(projection.profile.lifecycle_state)
    boundary.lifecycle = entityHeader.lifecycle
    entitySynonyms.value = projection.profile.semantic?.aliases || []
    boundary.description = projection.profile.description || ''
    boundary.publicContract = (projection.profile.identity_fields || []).join('、')
    featureRows.value = projection.cognitions.flatMap(group => group.attrs.map(attr => mapAttr(attr, group)))
    declaredStorageBindings.value = projection.storage_bindings || []
    projectedBindings = declaredStorageBindings.value.map(mapStorageBinding)
    objectViews.value = (projection.object_views || []).map(mapObjectView)
    relationCount.value = projection.relations?.length || 0
    logicCount.value = projection.rules?.length || 0
    actionCount.value = projection.actions?.length || 0
    const ids = projection.profile.identity_fields || []
    entityHeader.owner = ''
    identityRows.value = buildIdentityRows(ids, projection.cognitions)
  } else message.warning(projectionResult.message || '对象类型 Repository 暂不可用')
  if (projectedBindings.length) {
    bindings.value = projectedBindings
  } else if (bindingResult.state === ServiceStateEnum.Ready && bindingResult.data) {
    bindings.value = bindingResult.data.map(mapBinding)
  } else {
    bindings.value = []
  }
}
type CapabilityData = { relations: Array<{id:string;name:string;source:string;target:string;cardinality:string}> }
type ObjectHub = { mount(host:HTMLElement,config:Record<string,unknown>):{destroy():void;setTab(value:string,notify?:boolean):void}; relations(rows:CapabilityData['relations']):string }
const capabilityHost=ref<HTMLElement>(),relationsHost=ref<HTMLElement>(),capabilityTab=ref(String(route.query.tab||'schema'))
let capabilityView:{destroy():void;setTab(value:string,notify?:boolean):void}|undefined,capabilityDisposed=false
const capabilityData = ref<CapabilityData>()
const relationPage = useLocalList(() => capabilityData.value?.relations ?? [], workbenchContext)
async function installCapabilities(initialTab=String(route.query.tab||'schema')){
 if(!capabilityHost.value||capabilityDisposed)return
 const runtime=(window as Window & {CognitiveObjectCapabilities?:ObjectHub}).CognitiveObjectCapabilities
 if(!runtime)return
 capabilityView?.destroy()
 capabilityView=runtime.mount(capabilityHost.value,{objectType:entityType.value,ontologyVersion:String(route.query.schema_revision||''),scope:groupScope(route.query),apiFetch:cognitiveFetch,initialTab,
  onTab:(tab:string)=>{capabilityTab.value=tab},
  onTabChange:(tab:string)=>{void router.replace({query:{...route.query,tab}})},
  onData:(data:CapabilityData)=>{capabilityData.value=data},
  onNavigate:(tab:string,item?:{id:string;version:string})=>{const query={...route.query,object_type:entityType.value};if(tab==='queries')void router.push({name:'CognitiveFunctions',query:{...query,...(item?{function_id:item.id,version:item.version}:{})}});else void router.push({name:'CognitiveBusinessMap',query:{...query,page:tab==='actions'?'actions':'logic'}})}
 })
}
watch([relationsHost, () => relationPage.items], ([host, rows]) => {
  const runtime = (window as Window & { CognitiveObjectCapabilities?: ObjectHub }).CognitiveObjectCapabilities
  if (host && capabilityData.value && runtime) host.innerHTML = runtime.relations(rows.map(r => ({ ...r, cardinality: relationCardinalityLabel(r.cardinality) })))
}, { flush: 'post' })
watch([()=>route.params.entityType,()=>route.query.scope,()=>route.query.workspace_id],()=>{activeSection.value='boundary';capabilityData.value=undefined;void loadWorkbench();void installCapabilities()})
onMounted(async()=>{
 void loadWorkbench()
 if(!document.querySelector('link[data-object-capabilities]')){const css=document.createElement('link');css.rel='stylesheet';css.href='/object-capabilities.css?rev=20261020-consistency';css.dataset.objectCapabilities='';document.head.append(css)}
 try{if(!(window as Window & {CognitiveObjectCapabilities?:ObjectHub}).CognitiveObjectCapabilities)await new Promise<void>((resolve,reject)=>{const script=document.createElement('script');script.src='/object-capabilities.js?rev=20261213-relation';script.onload=()=>resolve();script.onerror=()=>reject(Error('对象能力视图加载失败'));document.head.append(script)});await installCapabilities()}catch(e){message.error(e instanceof Error?e.message:String(e))}
})
onBeforeUnmount(()=>{capabilityDisposed=true;workbenchLoad++;capabilityView?.destroy()})
</script>

<style scoped lang="scss">
.feature-table tbody tr.selected { background:#eff6ff; box-shadow:inset 3px 0 #2563eb; }
.entity-workbench-page{min-height:100%;color:var(--color-text-primary);background:#f5f7fa}.workbench-main{max-width:1500px;margin:0 auto;padding:24px 28px 64px}.topline{display:flex;align-items:center;justify-content:space-between;gap:12px;margin-bottom:18px}.back-link{color:#64748b;font-size:12px;text-decoration:none}.top-actions,.stage-actions{display:flex;gap:8px}.plain-button{min-height:32px;padding:7px 11px;border:1px solid #dce3ec;border-radius:6px;background:#fff;color:#64748b;font-size:11px;font-weight:700;cursor:pointer}.plain-button:hover{border-color:#93b4ed;color:#263248}.plain-button.primary{border-color:#2563eb;background:#2563eb;color:#fff}.entity-header{padding-bottom:18px}.eyebrow,.stage-kicker{color:#2563eb;font-size:10.5px;font-weight:700;letter-spacing:.08em}.title-line{display:flex;align-items:center;gap:10px;margin-top:6px;flex-wrap:wrap}.title-line h1{margin:0;font-family:system-ui,sans-serif;font-size:16px;font-weight:700;line-height:1.2}.title-line h1 code{margin-left:7px;color:#9CA3AF;font:11px "SFMono-Regular",Consolas,monospace}.revision-pill{padding:4px 7px;border:1px solid #d6e3fa;border-radius:5px;background:#eff6ff;color:#2563eb;font-size:10.5px;font-weight:700}.entity-description{max-width:880px;margin:7px 0;color:#64748b;font-size:12px;line-height:1.65}.semantic-row{display:flex;align-items:center;gap:8px;flex-wrap:wrap;margin-top:10px;color:#64748b;font-size:10px}.semantic-label{font-weight:700}.semantic-editor,.semantic-display{display:flex;align-items:center;gap:5px;flex-wrap:wrap;min-height:28px;padding:3px 7px;border:1px solid #E5E7EB;border-radius:5px;background:#fff}.semantic-display{border-color:transparent;background:transparent;padding-left:0}.semantic-tag{display:inline-flex;align-items:center;gap:4px;padding:4px 6px;border-radius:4px;background:#eff6ff;color:#2563eb;font-size:10.5px;font-weight:700}.semantic-tag button{padding:0;border:0;background:transparent;color:inherit;cursor:pointer}.semantic-editor input{min-width:140px;border:0;outline:0;font-size:10px}.text-button{padding:3px 5px;border:0;background:transparent;color:#2563eb;font-size:10px;font-weight:700;cursor:pointer}.text-button.muted{color:#9CA3AF}.text-button:disabled{opacity:.5}.empty-copy{color:#9CA3AF}.meta-grid{display:grid;grid-template-columns:repeat(5,minmax(0,1fr));margin-top:16px;border-top:1px solid #E5E7EB;border-bottom:1px solid #E5E7EB}.meta-grid>div{min-width:0;padding:10px 12px;border-left:1px solid #E5E7EB}.meta-grid>div:first-child{padding-left:0;border-left:0}.meta-grid span{display:block;margin-bottom:3px;color:#9CA3AF;font-size:10.5px}.meta-grid b,.meta-grid code{display:block;overflow:hidden;color:#263248;font-size:10px;text-overflow:ellipsis;white-space:nowrap}.meta-grid .good{color:#2563eb}.definition-layout{display:grid;grid-template-columns:188px minmax(0,1fr);gap:20px;align-items:start;margin-top:20px}.section-rail{position:sticky;top:16px;padding:9px;border:1px solid #E5E7EB;border-radius:8px;background:#ffffff}.rail-label{padding:3px 8px 9px;color:#9CA3AF;font-size:10.5px;font-weight:700;letter-spacing:.08em}.section-link{width:100%;min-height:40px;display:grid;grid-template-columns:22px minmax(0,1fr) 8px;align-items:center;gap:7px;padding:6px 8px;border:1px solid transparent;border-radius:6px;background:transparent;color:#64748b;font-size:11px;font-weight:650;text-align:left;cursor:pointer}.section-link:hover{background:#fff;color:#263248}.section-link.active{border-color:#c3d5d1;background:#fff;color:#2563eb;box-shadow:0 4px 12px rgba(34,70,62,.06)}.section-index{width:20px;height:20px;display:grid;place-items:center;border-radius:5px;background:#d8e2df;color:#536762;font-size:10.5px;font-weight:700}.section-link.active .section-index{background:#2563eb;color:#fff}.section-dot{width:7px;height:7px;border-radius:50%;background:#6ba99f}.section-dot.warn{background:#d58a27}.mobile-section-select{display:none}.workbench-surface{min-width:0;border:1px solid #E5E7EB;border-radius:8px;background:#fff;box-shadow:0 10px 28px rgba(30,55,49,.045)}.stage-head{display:flex;align-items:flex-start;justify-content:space-between;gap:20px;padding:18px 20px;border-bottom:1px solid #E5E7EB}.stage-head h2{margin:5px 0 0;font-size:17px}.stage-head p{max-width:700px;margin:5px 0 0;color:#64748b;font-size:11px;line-height:1.6}.stage-actions{flex-shrink:0}.stage-body{min-width:0}.section-block{padding:18px 20px;border-bottom:1px solid #E5E7EB}.section-block:last-child{border-bottom:0}.section-title{display:flex;align-items:center;justify-content:space-between;gap:12px;margin-bottom:12px}.section-title h3{margin:0;font-size:12px}.section-title p{margin:3px 0 0;color:#9CA3AF;font-size:10px;line-height:1.5}.status-tag{display:inline-flex;align-items:center;min-height:19px;padding:2px 6px;border-radius:4px;background:#edf1f0;color:#55635f;font-size:10px;font-weight:700;white-space:nowrap}.status-tag.good{background:#eff6ff;color:#2563eb}.status-tag.info{background:#eaf1fa;color:#245ea8}.status-tag.warn{background:#fff4e4;color:#a15c07}.status-tag.compact{margin-left:5px}.field-grid,.modal-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:12px 14px}.field{display:grid;gap:6px}.field.full,.modal-grid .full{grid-column:1/-1}.field>span,.modal-grid label>span,.projection-checks>span{color:#64748b;font-size:10px;font-weight:700}.field input,.field select,.field textarea,.modal-grid input,.modal-grid textarea{width:100%;padding:8px 10px;border:1px solid #dce3ec;border-radius:6px;background:#fff;color:#263248;font-size:11px}.field small{color:#9CA3AF;font-size:10.5px}.autonomy-list{border-top:1px solid #E5E7EB}.autonomy-row{display:grid;grid-template-columns:18px minmax(0,1fr) auto;gap:9px;align-items:center;padding:10px 0;border-bottom:1px solid #E5E7EB}.autonomy-row input{accent-color:#2563eb}.autonomy-row b{display:block;font-size:10px}.autonomy-row small{display:block;margin-top:2px;color:#9CA3AF;font-size:10.5px}.autonomy-row em{padding:4px 6px;border-radius:4px;background:#eff6ff;color:#2563eb;font-size:10px;font-style:normal;font-weight:700}.decision{display:grid;grid-template-columns:20px minmax(0,1fr);gap:8px;padding:10px 12px;border-left:3px solid #2563eb;background:#eff6ff;color:#315d56;font-size:10px;line-height:1.55}.decision>span{width:18px;height:18px;display:grid;place-items:center;border-radius:50%;background:#2563eb;color:#fff;font-size:10.5px;font-weight:700}.decision p{margin:0}.contract-table,.feature-table,.projection-table{width:100%;border-collapse:collapse}.table-scroll{overflow-x:auto}.contract-table th,.feature-table th,.projection-table th{padding:8px 9px;border-bottom:1px solid #dce3ec;background:#F9FAFB;color:#9CA3AF;font-size:10.5px;text-align:left;white-space:nowrap}.contract-table td,.feature-table td,.projection-table td{padding:10px 9px;border-bottom:1px solid #E5E7EB;color:#64748b;font-size:10px;vertical-align:top;line-height:1.5}.contract-table tr:last-child td,.feature-table tr:last-child td,.projection-table tr:last-child td{border-bottom:0}.contract-table code,.feature-table code,.projection-table code{display:block;margin-top:2px;color:#9CA3AF;font:8px "SFMono-Regular",Consolas,monospace}.empty-cell{padding:28px!important;color:#9CA3AF!important;text-align:center}.policy-grid{display:grid;grid-template-columns:repeat(3,1fr);border:1px solid #E5E7EB;border-radius:6px;overflow:hidden}.policy-grid>div{padding:11px 12px;border-left:1px solid #E5E7EB}.policy-grid>div:first-child{border-left:0}.policy-grid span,.principles small{display:block;color:#9CA3AF;font-size:10.5px}.policy-grid b{display:block;margin-top:5px;font-size:10px}.feature-toolbar{display:flex;align-items:center;gap:8px;flex-wrap:wrap;padding:12px 20px;border-bottom:1px solid #E5E7EB;background:#F9FAFB}.feature-toolbar>input{width:230px;min-height:30px;padding:6px 9px;border:1px solid #dce3ec;border-radius:6px;font-size:10px}.segments{display:flex;padding:2px;border:1px solid #E5E7EB;border-radius:6px;background:#edf2f1}.segments button{padding:5px 8px;border:0;border-radius:4px;background:transparent;color:#64748b;font-size:10.5px;font-weight:700;cursor:pointer}.segments button.active{background:#fff;color:#2563eb;box-shadow:0 1px 4px rgba(20,50,44,.08)}.feature-toolbar>span{margin-left:auto;color:#9CA3AF;font-size:10.5px}.feature-table{min-width:860px}.feature-table tbody tr{cursor:pointer}.feature-table tbody tr:hover{background:#f8faf9}.feature-table td>b{display:block;color:#263248;font-size:10px}.binding-ref{display:block!important;color:#245ea8!important}.row-action{width:25px;height:25px;border:1px solid transparent;border-radius:5px;background:transparent;color:#9CA3AF;font-size:15px;cursor:pointer}.table-note{padding:10px 20px;border-top:1px solid #E5E7EB;color:#9CA3AF;font-size:10.5px}.feature-inspector{display:flex;justify-content:space-between;gap:14px;margin:0 20px 16px;padding:12px;border:1px solid #dce3ec;border-radius:6px;background:#F9FAFB}.feature-inspector b{display:block;font-size:11px}.feature-inspector code{display:block;margin-top:2px;color:#9CA3AF;font-size:10px}.feature-inspector p{margin:6px 0 0;color:#64748b;font-size:10.5px}.binding-layout{display:grid;grid-template-columns:minmax(0,1.4fr) minmax(270px,.7fr);min-height:350px}.binding-list{border-right:1px solid #E5E7EB}.binding-row{width:100%;display:grid;grid-template-columns:minmax(120px,1fr) minmax(110px,.8fr) 75px 52px;gap:8px;align-items:center;padding:12px 15px;border:0;border-bottom:1px solid #E5E7EB;background:#fff;color:#64748b;text-align:left;cursor:pointer}.binding-row:hover{background:#f8faf9}.binding-row.active{box-shadow:inset 3px 0 #2563eb;background:#eff6ff}.binding-row b{display:block;color:#263248;font-size:10px}.binding-row code{display:block;margin-top:2px;color:#245ea8;font-size:10px}.binding-inspector{padding:18px;background:#fbfcfc}.binding-inspector h3{margin:0;font-size:12px}.binding-inspector>p{margin:5px 0 14px;color:#9CA3AF;font-size:10.5px;line-height:1.5}.binding-inspector dl{margin:0;border-top:1px solid #E5E7EB}.binding-inspector dl>div{display:grid;grid-template-columns:85px 1fr;gap:8px;padding:9px 0;border-bottom:1px solid #E5E7EB;font-size:10.5px}.binding-inspector dt{color:#9CA3AF}.binding-inspector dd{margin:0;color:#263248;overflow-wrap:anywhere}.query-plan{padding:16px 20px;border-top:1px solid #E5E7EB;background:#f9fbfa}.question{padding:9px 11px;border-left:3px solid #245ea8;background:#eaf1fa;color:#264e7f;font-size:10px}.plan-steps{display:grid;grid-template-columns:repeat(5,1fr);margin-top:11px;border:1px solid #E5E7EB;border-radius:6px;overflow:hidden}.plan-steps>div{min-height:80px;padding:9px;border-left:1px solid #E5E7EB;background:#fff}.plan-steps>div:first-child{border-left:0}.plan-steps span{display:block;color:#2563eb;font-size:10px;font-weight:700}.plan-steps b{display:block;margin-top:5px;font-size:10.5px}.plan-steps small{display:block;margin-top:4px;color:#9CA3AF;font-size:10px;line-height:1.4}.view-list{border-top:1px solid #E5E7EB}.view-row{display:grid;grid-template-columns:minmax(130px,.8fr) minmax(130px,.8fr) minmax(220px,1.4fr) 120px 65px;gap:9px;align-items:center;padding:11px 9px;border-bottom:1px solid #E5E7EB;color:#64748b;font-size:10.5px}.view-row.header{padding-top:7px;padding-bottom:7px;background:#F9FAFB;color:#9CA3AF;font-weight:700}.view-row b{display:block;color:#263248;font-size:10px}.view-row code{display:block;margin-top:2px;color:#9CA3AF;font-size:10px}.chips{display:flex;flex-wrap:wrap;gap:4px}.chips span{padding:2px 5px;border-radius:4px;background:#edf1f0;color:#52615d;font-size:10px}.principles{display:grid;grid-template-columns:repeat(3,1fr);border:1px solid #E5E7EB;border-radius:6px;overflow:hidden}.principles>div{padding:11px 12px;border-left:1px solid #E5E7EB}.principles>div:first-child{border-left:0}.principles b{display:block;font-size:10px}.graph-policy{display:grid;grid-template-columns:1fr 280px;gap:18px}.graph-policy h3{margin:0;font-size:12px}.graph-policy p,.graph-policy li{color:#64748b;font-size:10px;line-height:1.6}.graph-policy p{margin:5px 0 8px}.graph-policy ul{margin:0;padding-left:16px}.graph-sample{display:block;padding:12px;border:1px solid #E5E7EB;border-radius:6px;background:#F9FAFB;color:#263248;font:9px/1.7 "SFMono-Regular",Consolas,monospace;white-space:pre-wrap}.projection-table td.on{background:#eff6ff;color:#315d56}.projection-table td.off{color:#a2aca9}.release-grid{display:grid;grid-template-columns:minmax(0,1.35fr) minmax(250px,.65fr)}.check-list{border-right:1px solid #E5E7EB}.check-row{display:grid;grid-template-columns:20px minmax(0,1fr) auto;gap:9px;align-items:start;padding:12px 15px;border-bottom:1px solid #E5E7EB}.check-icon{width:18px;height:18px;display:grid;place-items:center;border-radius:50%;background:#eff6ff;color:#2563eb;font-size:10.5px;font-weight:700}.check-icon.warn{background:#fff4e4;color:#a15c07}.check-row b{display:block;font-size:10px}.check-row small{display:block;margin-top:2px;color:#9CA3AF;font-size:10.5px;line-height:1.45}.release-summary{padding:18px;background:#fbfcfc}.score{display:flex;align-items:flex-end;gap:6px}.score b{color:#2563eb;font-family:system-ui,sans-serif;font-size:24px;font-weight:700;line-height:1}.score span{padding-bottom:4px;color:#9CA3AF;font-size:10px}.release-summary>p{color:#64748b;font-size:10.5px;line-height:1.55}.release-summary dl{margin:14px 0;border-top:1px solid #E5E7EB}.release-summary dl>div{display:flex;justify-content:space-between;gap:8px;padding:8px 0;border-bottom:1px solid #E5E7EB;font-size:10.5px}.release-summary dt{color:#9CA3AF}.release-summary dd{margin:0;color:#263248;font-weight:650}.warn-text{color:#a15c07!important}.release-summary>.plain-button{width:100%}.dependency-links{display:flex;flex-wrap:wrap;gap:7px}.dependency-links button{padding:6px 8px;border:1px solid #E5E7EB;border-radius:5px;background:#fff;color:#245ea8;font-size:10.5px;font-weight:650;cursor:pointer}.modal-grid{padding:4px}.modal-grid label{display:grid;gap:6px}.projection-checks{display:flex;align-items:center;gap:9px;flex-wrap:wrap;padding-top:5px}.projection-checks label{display:flex;align-items:center;gap:4px;color:#64748b;font-size:10.5px}.modal-actions{display:flex;justify-content:flex-end;gap:8px}
@media(max-width:1000px){.meta-grid{grid-template-columns:repeat(3,1fr)}.meta-grid>div:nth-child(4){border-left:0;border-top:1px solid #E5E7EB}.plan-steps{grid-template-columns:repeat(3,1fr)}.plan-steps>div:nth-child(4){border-left:0;border-top:1px solid #E5E7EB}.plan-steps>div:nth-child(n+5){border-top:1px solid #E5E7EB}.projection-table{min-width:680px}}
@media(max-width:760px){.workbench-main{padding:16px 14px 48px}.topline,.stage-head{align-items:flex-start;flex-direction:column}.top-actions,.stage-actions{width:100%;flex-direction:column}.top-actions .plain-button,.stage-actions .plain-button{width:100%}.definition-layout{display:block;margin-top:16px}.section-rail{display:none}.mobile-section-select{display:block;width:100%;min-height:36px;margin-bottom:12px;padding:7px 9px;border:1px solid #dce3ec;border-radius:6px;background:#fff;color:#263248;font-size:11px}.meta-grid{grid-template-columns:1fr 1fr}.meta-grid>div,.meta-grid>div:nth-child(4){padding:9px 10px;border-top:1px solid #E5E7EB;border-left:1px solid #E5E7EB}.meta-grid>div:nth-child(odd){padding-left:0;border-left:0}.meta-grid>div:nth-child(-n+2){border-top:0}.field-grid,.modal-grid{grid-template-columns:1fr}.field.full,.modal-grid .full{grid-column:auto}.autonomy-row{grid-template-columns:18px minmax(0,1fr)}.autonomy-row em{grid-column:2;justify-self:start}.policy-grid,.principles,.graph-policy,.release-grid{grid-template-columns:1fr}.policy-grid>div,.principles>div{border-left:0;border-top:1px solid #E5E7EB}.policy-grid>div:first-child,.principles>div:first-child{border-top:0}.binding-layout{grid-template-columns:1fr}.binding-list,.check-list{border-right:0;border-bottom:1px solid #E5E7EB}.binding-row{grid-template-columns:1fr 1fr}.plan-steps{grid-template-columns:1fr}.plan-steps>div,.plan-steps>div:nth-child(4){border-left:0;border-top:1px solid #E5E7EB}.plan-steps>div:first-child{border-top:0}.view-row{grid-template-columns:1fr 1fr}.view-row.header{display:none}.view-row>*:nth-child(3){grid-column:1/-1}.feature-toolbar{align-items:stretch;flex-direction:column}.feature-toolbar>input{width:100%}.feature-toolbar>span{margin-left:0}}
.view-row small{display:block;margin-top:3px;color:#9CA3AF;font-size:10px;line-height:1.4}</style>
