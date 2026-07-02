<template>
  <section class="ds-page">
    <!-- Page header -->
    <div class="page-header">
      <div class="page-title">
        <h1>{{ t('cognitive.nav.dataSupply') }}</h1>
        <p>{{ t('cognitive.dataSupply.headerSubtitle') }}</p>
      </div>
      <div class="header-actions">
        <n-button size="small" secondary @click="goCollector">📁 采集器配置</n-button>
        <n-button size="small" secondary @click="openFileImport">📊 上传文件</n-button>
        <n-button size="small" type="primary" @click="registerVisible = true">🗄️ 注册数据源</n-button>
      </div>
    </div>

    <!-- 子页 tab -->
    <div class="sub-tabs">
      <button
        v-for="tab in subTabs"
        :key="tab.routeName"
        type="button"
        :class="['sub-tab', { active: activeSubTab === tab.routeName }]"
        @click="goSubTab(tab.routeName)">
        {{ t(tab.label) }}
      </button>
    </div>

    <!-- Summary bar -->
    <div class="summary-bar">
      <template v-if="summary">
        <div class="sum-stat"><strong>{{ summary.total }}</strong> RAW 来源</div>
        <div class="sum-stat good"><strong>{{ summary.healthy }}</strong> 正常</div>
        <div v-if="summary.error" class="sum-stat danger"><strong>{{ summary.error }}</strong> 异常</div>
        <div v-if="summary.pending" class="sum-stat warn"><strong>{{ summary.pending }}</strong> 待接入</div>
        <div class="sum-sep"></div>
        <div class="sum-stat"><strong>{{ summary.total_fields }}</strong> 字段</div>
        <div class="sum-progress">
          <div class="bar"><div class="bar-fill" :style="{ width: summary.mapped_percent + '%' }"></div></div>
          <div class="bar-label">已关联 {{ summary.mapped_fields }}/{{ summary.total_fields }} · {{ summary.mapped_percent }}%</div>
        </div>
      </template>
    </div>

    <!-- Pending draft assets — only shown when drafts exist -->
    <div v-if="draftAssets.length" class="pending-bind">
      <div class="pb-head">
        <div>
          <div class="pb-title">待绑定真实源</div>
          <div class="pb-sub">说明文件解析出的资产草稿必须匹配真实数据源，并由人工确认后才进入正式供给。</div>
        </div>
        <span class="pb-pill">{{ draftAssets.length }} 个草稿待处理</span>
      </div>
      <div v-if="draftAssets.length" class="pb-body">
        <div class="pb-queue">
          <div
            v-for="draft in draftAssets"
            :key="draft.id"
            :class="['pb-card', { active: selectedDraftId === draft.id }]"
            @click="selectedDraftId = draft.id">
            <div class="pb-card-name">{{ draft.name }}</div>
            <div class="pb-card-meta">来自 {{ draft.source_files.length }} 个文件 · {{ draft.table_count }} 张表 · {{ draft.field_count }} 字段</div>
            <span class="pb-card-status">{{ draftStatusLabel(draft.status) }}</span>
          </div>
        </div>
        <div class="pb-main">
          <div class="pb-section-title">绑定建议</div>
          <div v-if="selectedDraft" class="pb-route">
            <div class="pb-box">
              <h4>文件解析草稿</h4>
              <div class="pb-box-row"><span>草稿</span><strong>{{ selectedDraft.name }}</strong></div>
              <div class="pb-box-row"><span>表</span><strong>{{ selectedDraft.table_count }}</strong></div>
              <div class="pb-box-row"><span>字段</span><strong>{{ selectedDraft.field_count }}</strong></div>
            </div>
            <div class="pb-arrow">→</div>
            <div class="pb-box">
              <h4>推荐真实源</h4>
              <div class="pb-box-row"><span>连接</span><strong>{{ selectedDraft.recommended_source_name || '待选择' }}</strong></div>
              <div class="pb-box-row"><span>匹配</span><strong>{{ selectedDraft.match_summary || '等待后端返回匹配结果' }}</strong></div>
            </div>
          </div>
        </div>
        <div class="pb-side">
          <div class="pb-section-title">处理动作</div>
          <n-select v-model:value="draftSourceId" :options="schemaSourceOptions" placeholder="选择真实数据源" size="small" />
          <div class="pb-actions">
            <n-button type="primary" size="small" :loading="bindingDraft" :disabled="!selectedDraft || !draftSourceId" @click="handleBindSelectedDraft">绑定并进入差异确认</n-button>
            <n-button size="small" secondary @click="openFileImport">继续导入说明文件</n-button>
          </div>
          <div class="pb-warning">未匹配对象继续留在草稿队列，不会自动进入正式数据。</div>
        </div>
      </div>
    </div>

    <!-- Filter row -->
    <div class="filter-row">
      <n-input v-model:value="searchQuery" placeholder="搜索数据源名称、类型或地址..." size="small" clearable class="filter-search" />
      <div class="filter-tabs" aria-label="数据类型筛选">
        <span class="filter-tabs-label">类型</span>
        <button
          v-for="cat in catFilters"
          :key="cat.key"
          type="button"
          :class="['filter-tab', { active: filterCat === cat.key }]"
          @click="filterCat = cat.key">
          {{ cat.label }}{{ cat.key !== 'all' && categoryCounts[cat.key] ? ` ${categoryCounts[cat.key]}` : '' }}
        </button>
      </div>
      <span class="filter-count">{{ filteredCount }} / {{ sourceList.length }}</span>
    </div>

    <!-- Catalog grouped by category -->
    <template v-if="groupedSources.length">
      <div v-for="group in groupedSources" :key="group.cat" class="cat-section">
        <div class="cat-section-head">
          <span class="cat-label">{{ group.icon }} {{ group.label }}</span>
          <span class="cat-count">{{ group.items.length }}</span>
          <span class="cat-line"></span>
        </div>
        <div class="cat-grid">
          <div
            v-for="src in group.items"
            :key="src.id"
            :class="['src-card', { selected: selectedId === src.id, err: src.status === 'err' }]"
            @click="selectSource(src.id)">
            <div class="src-card-head">
              <span class="src-card-name">{{ src.name }}</span>
              <span :class="['src-type-badge', src.category]">{{ src.type }}</span>
            </div>
            <div v-if="src.host" class="src-card-host">{{ src.host }}</div>
            <div class="src-card-stats">{{ src.object_count }} {{ objectLabel(src.category) }} · {{ src.field_count }} 字段</div>
            <div class="src-card-foot">
              <span :class="['status-dot', src.status === 'ok' ? 'ok' : src.status === 'err' ? 'err' : 'pending']"></span>
              <span class="src-status-text">{{ statusLabel(src.status) }}</span>
              <span class="src-refreshed">{{ src.last_refreshed || '未刷新' }}</span>
              <div class="src-card-actions">
                <n-button size="tiny" secondary @click.stop="goGovernance(src.name)">治理</n-button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </template>
    <div v-else class="catalog-empty">没有匹配的数据源</div>

    <!-- Detail panel -->
    <div v-if="detail" class="detail-panel">
      <div class="dp-header">
        <h2>{{ detail.name }}</h2>
        <div class="dp-meta">
          <span :class="['ds-badge', detail.category]">{{ detail.type }}</span>
          <span>{{ detail.host }}{{ detail.database ? ' · ' + detail.database : '' }}</span>
          <span>{{ levelLabel(detail.level) }}</span>
          <span>刷新: {{ detail.last_refreshed || '未刷新' }}</span>
        </div>
        <div class="dp-actions">
          <n-button size="tiny" secondary @click="handleEditSource">编辑</n-button>
          <span class="phase2-pill" title="E-06 当前后端为模拟，Phase 2 再开放真实连接测试">测试连接 · Phase 2</span>
          <span class="phase2-pill" title="E-07 当前后端为固定返回，Phase 2 再开放真实 Schema 扫描">刷新 Schema · Phase 2</span>
          <n-button size="tiny" secondary @click="handleShowPermissions">权限</n-button>
          <n-button size="tiny" type="error" secondary :loading="deleting" @click="handleDeleteSource">删除</n-button>
        </div>
      </div>

      <!-- MQ topics -->
      <template v-if="detail.category === 'mq' && detail.topics?.length">
        <div class="dp-content">
          <div v-for="topic in detail.topics" :key="topic.name" class="mq-topic">
            <div class="mq-topic-name">{{ topic.name }}</div>
            <div class="mq-meta">
              <span>Schema: {{ topic.schema_format }}</span>
              <span>{{ topic.fields.length }} 字段</span>
              <span>映射 {{ topic.fields.filter(f => f.mapped_to).length }}/{{ topic.fields.length }}</span>
            </div>
            <div class="mq-cg">
              <span v-for="cg in topic.consumer_groups" :key="cg.name" :class="['mq-cg-badge', cg.status]">{{ cg.name }}{{ cg.lag > 0 ? ` · lag ${cg.lag}` : ' ✓' }}</span>
            </div>
            <table class="field-table">
              <thead><tr><th>字段</th><th>中文名</th><th>类型</th><th>映射</th></tr></thead>
              <tbody>
                <tr v-for="f in topic.fields" :key="f.name">
                  <td class="f-name">{{ f.name }}</td>
                  <td>{{ f.label || '-' }}</td>
                  <td class="f-type">{{ f.type }}</td>
                  <td>
                    <span v-if="f.mapped_to" class="f-mapped">→ {{ f.mapped_to }}</span>
                    <span v-else class="f-unmapped">○ 未映射</span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </template>

      <!-- File directory -->
      <template v-else-if="detail.category === 'file' && detail.directory">
        <div class="dp-content">
          <div class="dir-strategy">格式: {{ detail.directory.format }} · 编码: {{ detail.directory.encoding }} · 分隔符: "{{ detail.directory.delimiter }}" · 增量策略: {{ detail.directory.strategy }}</div>
          <pre class="dir-tree">{{ detail.directory.tree }}</pre>
          <template v-if="detail.objects?.length">
            <table class="field-table">
              <thead><tr><th>字段</th><th>中文名</th><th>类型</th><th>映射</th></tr></thead>
              <tbody>
                <tr v-for="f in detail.objects[0]?.fields" :key="f.name">
                  <td class="f-name">{{ f.name }}</td>
                  <td>{{ f.label || '-' }}</td>
                  <td class="f-type">{{ f.type }}</td>
                  <td>
                    <span v-if="f.mapped_to" class="f-mapped">→ {{ f.mapped_to }}</span>
                    <span v-else class="f-unmapped">○ 未映射</span>
                  </td>
                </tr>
              </tbody>
            </table>
          </template>
        </div>
      </template>

      <!-- DB / API objects -->
      <template v-else-if="detail.objects?.length">
        <div class="dp-obj-tabs">
          <span v-for="(obj, idx) in detail.objects" :key="obj.name" :class="['dp-obj-tab', { active: activeObjIdx === idx }]" @click="activeObjIdx = idx">
            <template v-if="obj.label">{{ obj.label }} <span class="obj-tab-code">{{ obj.name }}</span></template>
            <template v-else>{{ obj.name }}</template>
          </span>
        </div>
        <div class="dp-content">
          <div v-if="activeObj?.extract_path" class="extract-path">提取路径: {{ activeObj.extract_path }}</div>
          <table class="field-table">
            <thead><tr><th>字段</th><th>中文名</th><th>类型</th><th>映射</th></tr></thead>
            <tbody>
              <tr v-for="f in activeObj?.fields" :key="f.name">
                <td class="f-name">{{ f.name }}</td>
                <td>{{ f.label || '-' }}</td>
                <td class="f-type">{{ f.type }}</td>
                <td>
                  <span v-if="f.mapped_to" class="f-mapped">→ {{ f.mapped_to }}</span>
                  <span v-else class="f-unmapped">○ 未映射</span>
                </td>
              </tr>
            </tbody>
          </table>
          <div class="field-summary">已映射 {{ activeObj?.fields.filter(f => f.mapped_to).length }}/{{ activeObj?.fields.length }}</div>
        </div>
      </template>

      <template v-else>
        <div class="dp-content dp-empty">尚无 Schema · 实时扫描 Schema 属 Phase 2，请先通过注册/文件导入写入已确认字段元数据。</div>
      </template>
    </div>

    <!-- Permissions drawer -->
    <div v-if="permissionsVisible" class="perm-overlay" @click.self="permissionsVisible = false">
      <div class="perm-drawer">
        <div class="perm-header">
          <h3>权限列表</h3>
          <n-button size="tiny" quaternary @click="permissionsVisible = false">✕</n-button>
        </div>
        <table class="field-table">
          <thead><tr><th>角色</th><th>级别</th><th>授权人</th><th>过期</th></tr></thead>
          <tbody><tr v-for="p in permissions" :key="p.role"><td>{{ p.role }}</td><td>{{ p.level }}</td><td>{{ p.granted_by }}</td><td>{{ p.expires }}</td></tr></tbody>
        </table>
      </div>
    </div>

    <!-- Register Modal -->
    <n-modal v-model:show="registerVisible" preset="card" title="注册数据源" style="width: 520px" class="ds-modal">
      <div class="reg-form">
        <div class="reg-field">
          <label>名称</label>
          <n-input v-model:value="regForm.name" placeholder="数据源名称" />
        </div>
        <div class="reg-field">
          <label>类型</label>
          <n-select v-model:value="regForm.category" :options="categoryOptions" placeholder="选择类型" @update:value="regForm.type = ''" />
        </div>
        <div class="reg-field">
          <label>技术类型</label>
          <n-select v-model:value="regForm.type" :options="techTypeOptions" placeholder="选择技术类型" />
        </div>
        <div class="reg-field">
          <label>访问级别</label>
          <n-select v-model:value="regForm.level" :options="levelOptions" placeholder="选择级别" />
        </div>
        <div class="reg-field">
          <label>Host</label>
          <n-input v-model:value="regForm.host" placeholder="主机地址" />
        </div>
        <div v-if="regForm.category === 'db'" class="reg-row">
          <div class="reg-field">
            <label>Port</label>
            <n-input-number v-model:value="regForm.port" :min="1" :max="65535" placeholder="端口" />
          </div>
          <div class="reg-field">
            <label>Database</label>
            <n-input v-model:value="regForm.database" placeholder="数据库名" />
          </div>
        </div>
        <div v-if="regForm.category === 'db'" class="reg-row">
          <div class="reg-field">
            <label>用户名</label>
            <n-input v-model:value="regForm.user" placeholder="数据库用户名" />
          </div>
          <div class="reg-field">
            <label>密码</label>
            <n-input v-model:value="regForm.password" type="password" show-password-on="click" placeholder="数据库密码" />
          </div>
        </div>
      </div>
      <template #footer>
        <div class="reg-footer">
          <n-button @click="registerVisible = false">取消</n-button>
          <n-button type="primary" :loading="registering" @click="handleRegister">注册</n-button>
        </div>
      </template>
    </n-modal>

    <!-- AI File Import Modal -->
    <n-modal v-model:show="analyzeVisible" preset="card" title="AI 文件解析导入" style="width: 860px">
      <div class="analyze-body">
        <div class="wizard-note">上传的是数据库说明文件，不是真实数据源。系统会先生成资产草稿，草稿必须匹配真实数据源并人工确认后才进入正式供给。</div>
        <div class="step-indicator">
          <span v-for="step in 5" :key="step" :class="['step-dot', { active: fileImportStep === step, done: fileImportStep > step }]"></span>
        </div>

        <template v-if="fileImportStep === 1">
          <div class="file-upload-zone">
            <div class="fuz-title">上传数据库说明文件</div>
            <div class="fuz-desc">支持 Word、PDF、Excel、CSV、SQL DDL、TXT、JSON Schema，最多 5 个文件。</div>
            <n-upload
              multiple
              :max="5"
              accept=".csv,.xlsx,.xls,.docx,.doc,.pdf,.sql,.ddl,.txt,.json"
              :default-upload="false"
              @change="handleAnalyzeFileChange">
              <n-button>选择说明文件</n-button>
            </n-upload>
          </div>
          <div v-if="analyzeFiles.length" class="uploaded-files">
            <div v-for="file in analyzeFiles" :key="file.name" class="uploaded-file">
              <span class="uf-name">{{ file.name }}</span>
              <span class="uf-size">{{ formatFileSize(file.size) }}</span>
            </div>
          </div>
        </template>

        <template v-else-if="fileImportStep === 2">
          <div v-if="analyzing" class="ai-parsing">
            <div class="ap-spinner"></div>
            <div class="ap-text">AI 正在解析数据库、表和字段...</div>
            <div class="ap-model">{{ importJob?.model || parsingModel }}</div>
          </div>
          <div v-if="analyzeResult" class="parse-summary">
            <div class="parse-stat"><strong>{{ draftTables.length }}</strong><span>发现表</span></div>
            <div class="parse-stat"><strong>{{ selectedDraftFieldCount }}</strong><span>已选字段</span></div>
            <div class="parse-stat"><strong>{{ analyzeFiles.length }}</strong><span>来源文件</span></div>
          </div>
          <div v-for="table in draftTables" :key="table.name" class="draft-card">
            <div class="draft-head">
              <span>{{ table.label || table.name }}</span>
              <span class="draft-status">{{ table.field_count }} 字段</span>
            </div>
            <table class="field-table">
              <thead><tr><th>保留</th><th>字段</th><th>中文名</th><th>类型</th><th>样例</th></tr></thead>
              <tbody>
                <tr v-for="field in table.fields" :key="field.name">
                  <td><input v-model="field.selected" type="checkbox" /></td>
                  <td class="f-name">{{ field.name }}</td>
                  <td>{{ field.label || '-' }}</td>
                  <td class="f-type">{{ field.type }}</td>
                  <td class="f-sample">{{ field.sample || '-' }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </template>

        <template v-else-if="fileImportStep === 3">
          <div class="wizard-note">确认要保留的数据库、表和字段。未勾选字段不会进入后续真实源匹配。</div>
          <div class="draft-card">
            <div class="draft-head"><span>{{ draftName }}</span><span class="draft-status">资产草稿</span></div>
            <div class="draft-body">
              <div class="reg-field">
                <label>草稿名称</label>
                <n-input v-model:value="draftName" placeholder="例如：督查编码库草稿" />
              </div>
              <div class="parse-summary">
                <div class="parse-stat"><strong>{{ selectedDraftTables.length }}</strong><span>保留表</span></div>
                <div class="parse-stat"><strong>{{ selectedDraftFieldCount }}</strong><span>保留字段</span></div>
                <div class="parse-stat"><strong>{{ analyzeFiles.length }}</strong><span>来源文件</span></div>
              </div>
            </div>
          </div>
        </template>

        <template v-else-if="fileImportStep === 4">
          <div class="wizard-note">选择真实数据源后，系统读取真实库结构并与文件草稿比对；未匹配项不会自动入正式资产。</div>
          <div class="reg-field">
            <label>真实数据源连接</label>
            <n-select v-model:value="draftSourceId" :options="schemaSourceOptions" placeholder="选择已有真实数据源" />
          </div>
          <div v-if="matchResult" class="diff-list">
            <div v-for="item in matchResult.items" :key="item.object_name" class="diff-item">
              <div>
                <div class="diff-main">{{ item.object_name }}{{ item.target_name ? ` → ${item.target_name}` : '' }}</div>
                <div class="diff-sub">{{ item.summary }}</div>
              </div>
              <span :class="['diff-kind', item.status]">{{ matchStatusLabel(item.status) }} · {{ item.score }}%</span>
            </div>
          </div>
        </template>

        <template v-else>
          <div class="finish-box">
            <h3>确认入库</h3>
            <p>只有自动匹配或人工确认的对象会进入正式数据；缺失对象保留为草稿，不影响真实数据源状态。</p>
            <div v-if="importConfirmResult" class="evidence-list">
              <div class="evidence-item">入库对象：{{ importConfirmResult.imported_objects }}</div>
              <div class="evidence-item">入库字段：{{ importConfirmResult.imported_fields }}</div>
              <div class="evidence-item">保留草稿：{{ importConfirmResult.deferred_objects }}</div>
            </div>
          </div>
        </template>
      </div>
      <template #footer>
        <div class="reg-footer">
          <n-button @click="handleAnalyzeClose">取消</n-button>
          <n-button v-if="fileImportStep > 1 && fileImportStep < 5" @click="fileImportStep -= 1">上一步</n-button>
          <n-button v-if="fileImportStep === 1" type="primary" :loading="analyzing" :disabled="!analyzeFiles.length" @click="handleAnalyze">开始 AI 解析</n-button>
          <n-button v-else-if="fileImportStep === 2" type="primary" :disabled="!selectedDraftFieldCount" @click="fileImportStep = 3">确认导入范围</n-button>
          <n-button v-else-if="fileImportStep === 3" type="primary" @click="fileImportStep = 4">生成资产草稿</n-button>
          <n-button v-else-if="fileImportStep === 4" type="primary" :loading="bindingDraft" :disabled="!draftSourceId" @click="handleBindDraftFromModal">确认匹配</n-button>
          <n-button v-else type="primary" :loading="confirming" :disabled="!matchResult || !!importConfirmResult" @click="handleConfirmImport">确认入库</n-button>
        </div>
      </template>
    </n-modal>

    <!-- Edit Modal (E-08) -->
    <n-modal v-model:show="editVisible" preset="card" title="编辑数据源" style="width: 520px">
      <div class="reg-form">
        <div class="reg-field">
          <label>名称</label>
          <n-input v-model:value="editForm.name" placeholder="数据源名称" />
        </div>
        <div class="reg-field">
          <label>访问级别</label>
          <n-select v-model:value="editForm.level" :options="levelOptions" placeholder="选择级别" />
        </div>
        <div class="reg-field">
          <label>Host</label>
          <n-input v-model:value="editForm.host" placeholder="主机地址" />
        </div>
        <div v-if="detail?.category === 'db'" class="reg-row">
          <div class="reg-field">
            <label>Port</label>
            <n-input-number v-model:value="editForm.port" :min="1" :max="65535" placeholder="端口" />
          </div>
          <div class="reg-field">
            <label>Database</label>
            <n-input v-model:value="editForm.database" placeholder="数据库名" />
          </div>
        </div>
      </div>
      <template #footer>
        <div class="reg-footer">
          <n-button @click="editVisible = false">取消</n-button>
          <n-button type="primary" :loading="editing" @click="handleSaveEdit">保存</n-button>
        </div>
      </template>
    </n-modal>
  </section>
</template>
<script setup lang="ts">
import { t } from '@dintal/i18n'
import { NButton, NInput, NInputNumber, NModal, NSelect, NUpload, useDialog, useMessage } from 'naive-ui'
import type { UploadFileInfo } from 'naive-ui'
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { analyzeDatasourceFile, bindDataSupplyDraftSource, confirmDataSupplyDraftImport, createDataSupplyImportJob, createDatasource, deleteDatasource, getDataSupplyDraftAssets, getDatasourceDetail, getDatasourcePermissions, getDatasourcesList, getDatasourcesSummary, updateDatasource } from '../api/businessMap.api'
import { BackendStateEnum } from '../types'
import type { DataSupplyBindSourceResponse, DataSupplyConfirmImportResponse, DataSupplyDraftAsset, DataSupplyImportJobResponse, DatasourceAnalyzeResponse, DatasourceCreateRequest, DatasourceDeleteConflict, DatasourceDetailContract, DatasourceDraftTable, DatasourceItemContract, DatasourcePermissionContract, DatasourcesSummaryContract, DatasourceUpdateRequest } from '../types'

const message = useMessage()
const dialog = useDialog()
const router = useRouter()
const route = useRoute()

const subTabs = [
  { routeName: 'CognitiveMetamodel', label: 'cognitive.nav.dataSupply' },
  { routeName: 'CognitiveCollectionSchedule', label: 'cognitive.nav.collectionSchedule' }
] as const

const activeSubTab = computed(() => route.name as string)

function goSubTab(routeName: string): void {
  if (routeName === activeSubTab.value) return
  void router.push({ name: routeName })
}

function goGovernance(srcName: string) {
  void router.push({ name: 'CognitiveMetaGovernance', query: { src: srcName } })
}

function goCollector() {
  void router.push({ name: 'CognitiveFileCollector', params: { collectorId: 'col-001' } })
}

const summary = ref<DatasourcesSummaryContract | null>(null)
const sourceList = ref<DatasourceItemContract[]>([])
const categoryCounts = ref<Record<string, number>>({ all: 0, db: 0, api: 0, mq: 0, file: 0, upload: 0 })
const searchQuery = ref('')
const filterCat = ref('all')
const selectedId = ref('')
const detail = ref<DatasourceDetailContract | null>(null)
const activeObjIdx = ref(0)

const catFilters = [
  { key: 'all', label: '全部' },
  { key: 'db', label: '数据库' },
  { key: 'api', label: 'API' },
  { key: 'mq', label: '消息' },
  { key: 'file', label: '文件' },
  { key: 'upload', label: '上传' },
]

const CAT_META: Record<string, { label: string; icon: string }> = {
  db: { label: '数据库', icon: '🗄️' },
  api: { label: 'API / 服务', icon: '🔌' },
  mq: { label: '消息队列', icon: '📨' },
  file: { label: '文件存储', icon: '📁' },
  upload: { label: '本地上传', icon: '📤' },
}

const filteredSources = computed(() => {
  return sourceList.value.filter(s => {
    if (filterCat.value !== 'all' && s.category !== filterCat.value) return false
    if (searchQuery.value) {
      const q = searchQuery.value.toLowerCase()
      const text = [s.name, s.type, s.category, s.host].filter(Boolean).join(' ').toLowerCase()
      if (!text.includes(q)) return false
    }
    return true
  })
})

const filteredCount = computed(() => filteredSources.value.length)

const groupedSources = computed(() => {
  const groups: Record<string, DatasourceItemContract[]> = {}
  filteredSources.value.forEach(s => {
    if (!groups[s.category]) groups[s.category] = []
    ;(groups[s.category] as DatasourceItemContract[]).push(s)
  })
  return Object.entries(groups).map(([cat, items]) => ({
    cat,
    label: CAT_META[cat]?.label ?? cat,
    icon: CAT_META[cat]?.icon ?? '◈',
    items,
  }))
})

const activeObj = computed(() => detail.value?.objects?.[activeObjIdx.value] || null)
const draftAssets = ref<DataSupplyDraftAsset[]>([])
const selectedDraftId = ref('')
const draftSourceId = ref<string | null>(null)
const selectedDraft = computed(() => draftAssets.value.find(draft => draft.id === selectedDraftId.value) || null)
const schemaSourceOptions = computed(() => sourceList.value.filter(source => source.category === 'db' || source.level === 'schema').map(source => ({ label: `${source.name}（${source.type}）`, value: source.id })))

function levelLabel(level: string) { return { readwrite: '读写', read: '读取', schema: '仅Schema' }[level] || level }
function statusLabel(status: string) { return { ok: '正常', err: '连接异常', pending: '待接入' }[status] || status }
function objectLabel(cat: string) { return { api: '端点', file: '对象', mq: 'Topics' }[cat] || '表' }
function draftStatusLabel(status: DataSupplyDraftAsset['status']) { return { pending_source_binding: '待绑定真实源', partial_matched: '部分匹配', ready_to_confirm: '待确认入库', deferred: '暂不绑定' }[status] || status }
function matchStatusLabel(status: string) { return { auto: '自动匹配', candidate: '需确认', missing: '未匹配' }[status] || status }
function formatFileSize(size: number) { return size > 1024 * 1024 ? `${(size / 1024 / 1024).toFixed(1)}MB` : `${Math.max(1, Math.round(size / 1024))}KB` }

function openFileImport() {
  analyzeVisible.value = true
  resetFileImportState()
}

// --- Load data ---
async function loadSummary() {
  const res = await getDatasourcesSummary()
  if (res.state === BackendStateEnum.Ready && res.data) summary.value = res.data
}

async function loadList() {
  const res = await getDatasourcesList('all')
  if (res.state === BackendStateEnum.Ready && res.data) {
    sourceList.value = res.data.sources
    const counts = res.data.category_counts || {}
    categoryCounts.value = { all: res.data.total, db: counts.db || 0, api: counts.api || 0, mq: counts.mq || 0, file: counts.file || 0, upload: counts.upload || 0 }
  }
}

async function loadDraftAssets() {
  const res = await getDataSupplyDraftAssets()
  if (res.state === BackendStateEnum.Ready && res.data) {
    draftAssets.value = res.data.drafts
    if (!selectedDraftId.value && res.data.drafts[0]) selectedDraftId.value = res.data.drafts[0].id
  }
}

async function selectSource(id: string) {
  selectedId.value = id
  activeObjIdx.value = 0
  const res = await getDatasourceDetail(id)
  if (res.state === BackendStateEnum.Ready && res.data) detail.value = res.data
  else detail.value = null
}

const permissionsVisible = ref(false)
const permissions = ref<DatasourcePermissionContract[]>([])

async function handleShowPermissions() {
  if (!selectedId.value) return
  const res = await getDatasourcePermissions(selectedId.value)
  if (res.state === BackendStateEnum.Ready && res.data) {
    permissions.value = res.data.permissions
    permissionsVisible.value = true
  } else {
    message.error(res.message || '获取权限失败')
  }
}

// --- Register Modal ---
const registerVisible = ref(false)
const registering = ref(false)
const categoryOptions = [
  { label: '数据库', value: 'db' },
  { label: 'API', value: 'api' },
  { label: '消息队列', value: 'mq' },
  { label: '文件目录', value: 'file' }
]
const levelOptions = [
  { label: '读写', value: 'readwrite' },
  { label: '只读', value: 'read' },
  { label: '仅 Schema', value: 'schema' }
]
const techTypeMap: Record<string, { label: string; value: string }[]> = {
  db: [
    { label: 'MySQL', value: 'MySQL' },
    { label: 'PostgreSQL', value: 'PostgreSQL' },
    { label: 'Oracle', value: 'Oracle' },
    { label: 'SQL Server', value: 'SQL Server' },
    { label: 'ClickHouse', value: 'ClickHouse' }
  ],
  api: [
    { label: 'REST', value: 'REST' },
    { label: 'GraphQL', value: 'GraphQL' },
    { label: 'gRPC', value: 'gRPC' },
    { label: 'WebService', value: 'WebService' }
  ],
  mq: [
    { label: 'Kafka', value: 'Kafka' },
    { label: 'RabbitMQ', value: 'RabbitMQ' },
    { label: 'RocketMQ', value: 'RocketMQ' },
    { label: 'Pulsar', value: 'Pulsar' }
  ],
  file: [
    { label: 'OBS', value: 'OBS' },
    { label: 'S3', value: 'S3' },
    { label: 'MinIO', value: 'MinIO' },
    { label: '本地目录', value: 'Local' },
    { label: 'HDFS', value: 'HDFS' }
  ]
}
const techTypeOptions = computed(() => techTypeMap[regForm.value.category] ?? [])
const regForm = ref<{ name: string; category: DatasourceCreateRequest['category']; type: string; level: DatasourceCreateRequest['level']; host: string; port: number | null; database: string; user: string; password: string }>({
  name: '', category: 'db', type: '', level: 'read', host: '', port: null, database: '', user: '', password: ''
})

async function handleRegister() {
  const f = regForm.value
  if (!f.name || !f.type) { message.warning('请填写名称和技术类型'); return }
  registering.value = true
  const connection: Record<string, unknown> = { host: f.host }
  if (f.category === 'db') {
    connection.port = f.port
    connection.database = f.database
    if (f.user) connection.user = f.user
    if (f.password) connection.password = f.password
  }
  const res = await createDatasource({ name: f.name, category: f.category, type: f.type, level: f.level, connection })
  registering.value = false
  if (res.state === BackendStateEnum.Ready && res.data) {
    message.success(res.data.message || '注册成功')
    registerVisible.value = false
    regForm.value = { name: '', category: 'db', type: '', level: 'read', host: '', port: null, database: '', user: '', password: '' }
    void loadSummary(); void loadList()
  } else {
    message.error(res.message || '注册失败')
  }
}

// --- AI File Import Modal ---
const analyzeVisible = ref(false)
const analyzing = ref(false)
const confirming = ref(false)
const bindingDraft = ref(false)
const analyzeFiles = ref<File[]>([])
const analyzeResult = ref<DatasourceAnalyzeResponse | null>(null)
const importJob = ref<DataSupplyImportJobResponse | null>(null)
const matchResult = ref<DataSupplyBindSourceResponse | null>(null)
const importConfirmResult = ref<DataSupplyConfirmImportResponse | null>(null)
const draftName = ref('')
const fileImportStep = ref(1)
const parsingModel = computed(() => analyzeFiles.value.some(file => /\.(docx?|pdf)$/i.test(file.name)) ? 'qwen-vl-max' : 'deepseek-v3')
const draftTables = computed<DatasourceDraftTable[]>(() => {
  if (!analyzeResult.value) return []
  if (analyzeResult.value.tables?.length) return analyzeResult.value.tables.map(table => ({ ...table, fields: table.fields.map(field => ({ ...field, selected: field.selected ?? field.confidence !== 'low' })) }))
  return [{ name: analyzeResult.value.suggested_name, field_count: analyzeResult.value.fields.length, fields: analyzeResult.value.fields.map(field => ({ ...field, selected: field.selected ?? true })) }]
})
const selectedDraftTables = computed(() => draftTables.value.map(table => ({ ...table, fields: table.fields.filter(field => field.selected) })).filter(table => table.fields.length))
const selectedDraftFieldCount = computed(() => selectedDraftTables.value.reduce((sum, table) => sum + table.fields.length, 0))

function resetFileImportState() {
  analyzeFiles.value = []
  analyzeResult.value = null
  importJob.value = null
  matchResult.value = null
  importConfirmResult.value = null
  draftName.value = ''
  fileImportStep.value = 1
}

function handleAnalyzeFileChange(data: { fileList: UploadFileInfo[] }) {
  analyzeFiles.value = data.fileList.map(item => item.file).filter((file): file is File => Boolean(file)).slice(0, 5)
  analyzeResult.value = null
  matchResult.value = null
  importConfirmResult.value = null
}

async function handleAnalyze() {
  if (!analyzeFiles.value.length) return
  analyzing.value = true
  const jobRes = await createDataSupplyImportJob(analyzeFiles.value)
  if (jobRes.state === BackendStateEnum.Ready && jobRes.data) importJob.value = jobRes.data
  const res = await analyzeDatasourceFile(analyzeFiles.value[0]!)
  analyzing.value = false
  if (res.state === BackendStateEnum.Ready && res.data) {
    analyzeResult.value = res.data
    draftName.value = `${res.data.suggested_name || analyzeFiles.value[0]!.name}草稿`
    fileImportStep.value = 2
  } else {
    message.error(res.message || jobRes.message || '文件解析失败')
  }
}

async function bindDraft(draftId: string) {
  if (!draftSourceId.value) return null
  bindingDraft.value = true
  const res = await bindDataSupplyDraftSource(draftId, {
    source_id: draftSourceId.value,
    selected_tables: selectedDraftTables.value.map(table => ({ name: table.name, fields: table.fields.map(field => field.name) }))
  })
  bindingDraft.value = false
  if (res.state === BackendStateEnum.Ready && res.data) {
    matchResult.value = res.data
    return res.data
  }
  message.error(res.message || '绑定真实源失败')
  return null
}

async function handleBindDraftFromModal() {
  const draftId = importJob.value?.draft_asset_id || selectedDraftId.value
  if (!draftId) { message.warning('缺少草稿 ID，等待后端返回 import job'); return }
  const result = await bindDraft(draftId)
  if (result) fileImportStep.value = 5
}

async function handleBindSelectedDraft() {
  if (!selectedDraft.value) return
  const result = await bindDraft(selectedDraft.value.id)
  if (result) {
    analyzeVisible.value = true
    fileImportStep.value = 5
  }
}

async function handleConfirmImport() {
  const draftId = importJob.value?.draft_asset_id || selectedDraftId.value
  if (!draftId || !draftSourceId.value || !matchResult.value) return
  confirming.value = true
  const res = await confirmDataSupplyDraftImport(draftId, {
    source_id: draftSourceId.value,
    confirmed_items: matchResult.value.items.filter(item => item.status !== 'missing').map(item => ({ object_name: item.object_name, target_name: item.target_name, fields: selectedDraftTables.value.find(table => table.name === item.object_name)?.fields.map(field => field.name) || [] }))
  })
  confirming.value = false
  if (res.state === BackendStateEnum.Ready && res.data) {
    importConfirmResult.value = res.data
    message.success(res.data.message || '已确认入库')
    void loadDraftAssets(); void loadSummary(); void loadList()
  } else {
    message.error(res.message || '确认入库失败')
  }
}

function handleAnalyzeClose() {
  analyzeVisible.value = false
}

// --- Edit Modal (E-08) ---
const editVisible = ref(false)
const editing = ref(false)
const editForm = ref<{ name: string; level: DatasourceCreateRequest['level']; host: string; port: number | null; database: string }>({
  name: '', level: 'read', host: '', port: null, database: ''
})

function handleEditSource() {
  if (!detail.value) return
  editForm.value = {
    name: detail.value.name,
    level: detail.value.level as DatasourceCreateRequest['level'],
    host: detail.value.host,
    port: null,
    database: detail.value.database || ''
  }
  editVisible.value = true
}

async function handleSaveEdit() {
  if (!selectedId.value) return
  editing.value = true
  const body: DatasourceUpdateRequest = {}
  const d = detail.value
  if (d && editForm.value.name !== d.name) body.name = editForm.value.name
  if (d && editForm.value.level !== d.level) body.level = editForm.value.level
  const connection: Record<string, unknown> = { host: editForm.value.host }
  if (d?.category === 'db') { connection.port = editForm.value.port; connection.database = editForm.value.database }
  body.connection = connection

  const res = await updateDatasource(selectedId.value, body)
  editing.value = false
  if (res.state === BackendStateEnum.Ready && res.data) {
    message.success(res.data.message || '已更新')
    editVisible.value = false
    void selectSource(selectedId.value)
    void loadList()
  } else {
    message.error(res.message || '更新失败')
  }
}

// --- Delete (E-09) ---
const deleting = ref(false)

function handleDeleteSource() {
  if (!detail.value) return
  dialog.warning({
    title: '确认删除',
    content: `确定要删除数据源「${detail.value.name}」吗？已映射的字段将变为未映射状态。`,
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: () => { void doDelete() }
  })
}

async function doDelete() {
  if (!selectedId.value) return
  deleting.value = true
  const res = await deleteDatasource(selectedId.value)
  deleting.value = false
  if (res.state === BackendStateEnum.Ready && res.data) {
    message.success(res.data.message || '已删除')
    detail.value = null
    selectedId.value = ''
    void loadSummary(); void loadList()
  } else if (res.status === 409 && res.data) {
    const conflict = res.data as unknown as DatasourceDeleteConflict
    message.error(`${conflict.message}（依赖: ${conflict.dependencies.join(', ')}）`)
  } else {
    message.error(res.message || '删除失败')
  }
}

onMounted(() => { void loadSummary(); void loadList(); void loadDraftAssets() })
</script>
<style lang="scss" scoped>
.ds-page { padding: 24px 32px 60px; color: var(--ink); }

/* Page header */
.page-header { display: flex; align-items: flex-end; justify-content: space-between; gap: 18px; margin-bottom: 20px; }
.page-title { h1 { font-family: Georgia, serif; font-size: 26px; line-height: 1.1; margin: 0; } p { font-size: 12px; color: var(--muted); max-width: 600px; line-height: 1.7; margin-top: 6px; margin-bottom: 0; } }
.header-actions { display: flex; gap: 8px; flex-shrink: 0; }

.sub-tabs { display: flex; gap: 0; border-bottom: 2px solid rgba(148, 163, 184, 0.14); margin-bottom: 18px; }
.sub-tab { padding: 10px 18px; border: 0; background: none; color: var(--muted); font-size: 13px; font-weight: 700; cursor: pointer; border-bottom: 2px solid transparent; margin-bottom: -2px; font-family: inherit; transition: color 0.12s;
  &:hover { color: var(--graph); }
  &.active { color: var(--graph); border-bottom-color: var(--graph); }
}

/* Summary bar */
.summary-bar { display: flex; align-items: center; gap: 16px; padding: 14px 20px; border-radius: 12px; background: var(--panel); border: 1px solid rgba(148, 163, 184, 0.1); margin-bottom: 20px; flex-wrap: wrap; }
.sum-stat { font-size: 13px; color: var(--muted); strong { font-size: 18px; font-weight: 800; color: var(--ink); margin-right: 2px; } &.good strong { color: var(--good); } &.danger strong { color: var(--danger); } &.warn strong { color: var(--gap); } }
.sum-sep { width: 1px; height: 24px; background: rgba(148, 163, 184, 0.1); }
.sum-progress { flex: 1; min-width: 120px; max-width: 200px; .bar { height: 6px; border-radius: 3px; background: rgba(96, 165, 250, 0.08); overflow: hidden; } .bar-fill { height: 100%; background: var(--graph); border-radius: 3px; transition: width 0.3s; } .bar-label { font-size: 10px; color: var(--faint); margin-top: 3px; } }

/* Pending drafts */
.pending-bind { margin-bottom: 20px; border: 1px solid rgba(96, 165, 250, 0.12); border-radius: 14px; background: rgba(96, 165, 250, 0.03); overflow: hidden; }
.pb-head { display: flex; justify-content: space-between; gap: 12px; padding: 14px 18px; border-bottom: 1px solid rgba(96, 165, 250, 0.1); }
.pb-title { font-size: 15px; font-weight: 800; color: var(--graph); }
.pb-sub { margin-top: 3px; font-size: 12px; color: var(--faint); }
.pb-pill { align-self: flex-start; padding: 3px 8px; border-radius: 999px; background: rgba(251, 191, 36, 0.12); color: var(--gap); font-size: 11px; font-weight: 700; }
.pb-body { display: grid; grid-template-columns: 220px 1fr 230px; gap: 12px; padding: 14px; }
.pb-queue, .pb-main, .pb-side { border: 1px solid rgba(148, 163, 184, 0.08); border-radius: 10px; background: var(--panel); padding: 12px; }
.pb-section-title { margin-bottom: 8px; color: var(--muted); font-size: 11px; font-weight: 800; }
.pb-card { padding: 10px; border: 1px solid rgba(148, 163, 184, 0.08); border-radius: 8px; cursor: pointer; & + & { margin-top: 8px; } &.active { border-color: var(--graph); background: rgba(96, 165, 250, 0.04); } }
.pb-card-name { font-size: 13px; font-weight: 800; color: var(--ink); }
.pb-card-meta, .pb-warning, .pb-empty { margin-top: 4px; color: var(--faint); font-size: 11px; line-height: 1.5; }
.pb-card-status { display: inline-block; margin-top: 8px; padding: 2px 6px; border-radius: 4px; background: rgba(251, 191, 36, 0.12); color: var(--gap); font-size: 10px; font-weight: 800; }
.pb-route { display: grid; grid-template-columns: 1fr auto 1fr; gap: 10px; align-items: center; }
.pb-box { border: 1px solid rgba(148, 163, 184, 0.08); border-radius: 8px; padding: 10px; h4 { margin: 0 0 8px; font-size: 12px; color: var(--ink); } }
.pb-box-row { display: flex; justify-content: space-between; gap: 8px; padding: 4px 0; font-size: 11px; span { color: var(--faint); } strong { color: var(--graph); } }
.pb-arrow { color: var(--graph); font-weight: 900; }
.pb-actions { display: flex; flex-direction: column; gap: 8px; margin-top: 10px; }
.pb-empty { padding: 16px; }

/* Filter row */
.filter-row { display: flex; align-items: center; gap: 12px; margin-bottom: 18px; flex-wrap: wrap; }
.filter-search { flex: 1; min-width: 200px; max-width: 320px; }
.filter-tabs { display: inline-flex; align-items: center; gap: 0; border: 1px solid rgba(148, 163, 184, 0.14); border-radius: 7px; background: var(--panel); overflow: hidden; }
.filter-tabs-label { display: inline-flex; align-items: center; height: 28px; padding: 0 9px; border-right: 1px solid rgba(148, 163, 184, 0.12); color: var(--faint); font-size: 11px; font-weight: 800; }
.filter-tab { height: 28px; padding: 0 10px; border: 0; border-right: 1px solid rgba(148, 163, 184, 0.1); background: transparent; color: var(--faint); font-size: 11px; font-weight: 700; cursor: pointer; transition: all 0.12s; white-space: nowrap; &:last-child { border-right: 0; } &:hover { color: var(--graph); background: rgba(96, 165, 250, 0.04); } &.active { color: var(--graph); background: rgba(96, 165, 250, 0.09); box-shadow: inset 0 -2px 0 var(--graph); } }
.filter-count { font-size: 11px; color: var(--faint); margin-left: auto; }

/* Catalog sections */
.cat-section { margin-bottom: 28px; }
.cat-section-head { display: flex; align-items: center; gap: 8px; margin-bottom: 12px; }
.cat-label { font-size: 11px; font-weight: 900; text-transform: uppercase; letter-spacing: 0.06em; color: var(--faint); }
.cat-count { font-size: 10px; font-weight: 700; padding: 2px 7px; border-radius: 999px; background: rgba(148, 163, 184, 0.1); color: var(--faint); }
.cat-line { flex: 1; height: 1px; background: rgba(148, 163, 184, 0.08); }
.cat-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(220px, 1fr)); gap: 12px; }
.catalog-empty { padding: 40px; text-align: center; color: var(--faint); font-size: 13px; }

/* Source cards */
.src-card { padding: 12px 14px; border-radius: 12px; background: var(--panel); border: 1px solid rgba(148, 163, 184, 0.1); cursor: pointer; transition: all 0.12s; display: flex; flex-direction: column; gap: 6px; &:hover { border-color: rgba(96, 165, 250, 0.3); box-shadow: 0 2px 8px rgba(148, 163, 184, 0.06); } &.selected { border-color: var(--graph); box-shadow: 0 0 0 2px rgba(96, 165, 250, 0.12); } &.err { border-left: 3px solid var(--danger); } }
.src-card-head { display: flex; align-items: center; gap: 8px; }
.src-card-name { font-size: 13px; font-weight: 700; flex: 1; line-height: 1.3; }
.src-type-badge { font-size: 10px; font-weight: 700; padding: 2px 6px; border-radius: 4px; flex-shrink: 0; &.db { background: rgba(96, 165, 250, 0.08); color: var(--graph); } &.api { background: rgba(96, 165, 250, 0.08); color: var(--graph); } &.mq { background: rgba(124, 58, 237, 0.08); color: #7c3aed; } &.file { background: rgba(245, 158, 11, 0.08); color: var(--source); } }
.src-card-host { font-size: 11px; color: var(--faint); font-family: 'SF Mono', Menlo, monospace; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.src-card-stats { font-size: 11px; color: var(--faint); }
.gov-rows { display: grid; gap: 3px; }
.gov-row { display: grid; grid-template-columns: 52px 1fr 32px; align-items: center; gap: 6px; }
.gov-row-label { font-size: 9px; color: var(--faint); font-weight: 600; white-space: nowrap; }
.gov-bar { height: 3px; border-radius: 2px; background: rgba(96, 165, 250, 0.07); overflow: hidden; }
.gov-bar-fill { height: 100%; border-radius: 2px; background: var(--graph); transition: width 0.3s; }
.gov-row-pct { font-size: 9px; color: var(--faint); text-align: right; }
.src-card-foot { display: flex; align-items: center; gap: 6px; font-size: 11px; }
.src-status-text { color: var(--faint); }
.src-refreshed { margin-left: auto; color: var(--faint); font-size: 10px; }
.src-card-actions { display: flex; gap: 4px; opacity: 0; transition: opacity 0.12s; }
.src-card:hover .src-card-actions { opacity: 1; }
.status-dot { width: 7px; height: 7px; border-radius: 50%; flex-shrink: 0; &.ok { background: var(--good); } &.err { background: var(--danger); } &.pending { background: var(--missing); } }

/* Detail panel */
.detail-panel { border: 1px solid rgba(148, 163, 184, 0.1); border-radius: 12px; background: var(--panel); overflow: hidden; }
.dp-header { padding: 16px 20px; border-bottom: 1px solid rgba(148, 163, 184, 0.1); display: flex; align-items: center; gap: 12px; flex-wrap: wrap; h2 { font-family: Georgia, serif; font-size: 18px; font-weight: 700; } }
.dp-meta { font-size: 11px; color: var(--faint); display: flex; gap: 8px; align-items: center; flex-wrap: wrap; }
.dp-actions { margin-left: auto; display: flex; gap: 6px; }
.phase2-pill { display: inline-flex; align-items: center; padding: 3px 7px; border: 1px solid rgba(251, 191, 36, 0.22); border-radius: 6px; background: rgba(251, 191, 36, 0.08); color: var(--gap); font-size: 10px; font-weight: 800; cursor: default; }
.dp-obj-tabs { display: flex; gap: 0; border-bottom: 1px solid rgba(148, 163, 184, 0.1); padding: 0 20px; flex-wrap: wrap; }
.dp-obj-tab { padding: 9px 14px; font-size: 12px; font-weight: 600; color: var(--faint); cursor: pointer; border-bottom: 2px solid transparent; &:hover { color: var(--ink); } &.active { color: var(--graph); border-bottom-color: var(--graph); } }
.obj-tab-code { font-size: 10px; font-weight: 400; color: var(--faint); margin-left: 2px; }
.dp-content { padding: 16px 20px; }
.dp-empty { text-align: center; padding: 40px; color: var(--faint); }
.extract-path { font-size: 11px; color: var(--faint); margin-bottom: 8px; }
.field-summary { padding: 8px 0; font-size: 11px; color: var(--faint); }

/* Field table */
.field-table { width: 100%; border-collapse: collapse; font-size: 12px; margin-top: 8px; th { text-align: left; padding: 6px 10px; font-size: 10px; font-weight: 700; color: var(--faint); text-transform: uppercase; border-bottom: 1px solid rgba(148, 163, 184, 0.1); background: rgba(148, 163, 184, 0.04); } td { padding: 6px 10px; border-bottom: 1px solid rgba(148, 163, 184, 0.07); } }
.f-name { font-weight: 600; font-family: 'SF Mono', Menlo, monospace; font-size: 11px; }
.f-type { color: var(--faint); font-family: 'SF Mono', Menlo, monospace; font-size: 10px; }
.f-mapped { color: var(--graph); font-weight: 600; font-size: 11px; }
.f-unmapped { color: var(--faint); font-size: 11px; }

/* MQ */
.mq-topic { padding: 12px 0; border-bottom: 1px solid rgba(148, 163, 184, 0.1); &:last-child { border-bottom: 0; } }
.mq-topic-name { font-size: 13px; font-weight: 700; margin-bottom: 4px; }
.mq-meta { font-size: 11px; color: var(--faint); display: flex; gap: 12px; flex-wrap: wrap; margin-bottom: 6px; }
.mq-cg { display: flex; gap: 6px; flex-wrap: wrap; margin-bottom: 6px; }
.mq-cg-badge { font-size: 10px; padding: 3px 8px; border-radius: 5px; font-weight: 600; &.ok { background: rgba(74, 222, 128, 0.08); color: var(--good); } &.lag { background: rgba(251, 191, 36, 0.1); color: var(--gap); } }

/* File */
.dir-strategy { font-size: 11px; color: var(--faint); margin-bottom: 8px; }
.dir-tree { font-family: 'SF Mono', Menlo, monospace; font-size: 11px; color: var(--muted); line-height: 1.8; padding: 12px 16px; background: rgba(148, 163, 184, 0.05); border-radius: 8px; margin: 8px 0; white-space: pre; }

/* Permissions drawer */
.perm-overlay { position: fixed; inset: 0; background: rgba(0, 0, 0, 0.5); z-index: 100; display: flex; justify-content: flex-end; }
.perm-drawer { width: 400px; background: var(--panel); padding: 20px; overflow-y: auto; animation: slide-in 0.2s ease; }
.perm-header { display: flex; align-items: center; justify-content: space-between; margin-bottom: 16px; h3 { font-size: 16px; font-weight: 700; } }
@keyframes slide-in { from { transform: translateX(100%); } to { transform: translateX(0); } }

/* Register modal */
.reg-form { display: flex; flex-direction: column; gap: 14px; }
.reg-field { display: flex; flex-direction: column; gap: 4px; label { font-size: 12px; font-weight: 600; color: var(--muted); } }
.reg-row { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
.reg-footer { display: flex; justify-content: flex-end; gap: 8px; }

/* AI Analyze modal */
.analyze-body { display: flex; flex-direction: column; gap: 12px; }
.wizard-note { padding: 12px 14px; border: 1px solid rgba(96, 165, 250, 0.12); border-radius: 10px; background: rgba(96, 165, 250, 0.04); color: var(--muted); font-size: 12px; line-height: 1.6; }
.step-indicator { display: flex; gap: 8px; }
.step-dot { width: 8px; height: 8px; border-radius: 50%; background: rgba(148, 163, 184, 0.12); &.active { background: var(--graph); } &.done { background: var(--good); } }
.file-upload-zone { padding: 24px; border: 2px dashed rgba(96, 165, 250, 0.18); border-radius: 12px; text-align: center; background: rgba(96, 165, 250, 0.02); }
.fuz-title { font-size: 15px; font-weight: 800; color: var(--ink); }
.fuz-desc { margin: 6px 0 14px; color: var(--faint); font-size: 12px; }
.uploaded-files { display: grid; gap: 8px; }
.uploaded-file { display: flex; align-items: center; gap: 8px; padding: 9px 12px; border: 1px solid rgba(148, 163, 184, 0.08); border-radius: 8px; background: var(--panel); }
.uf-name { flex: 1; color: var(--ink); font-size: 12px; font-weight: 700; }
.uf-size { color: var(--faint); font-size: 10px; }
.ai-parsing { display: flex; align-items: center; gap: 10px; padding: 14px; border-radius: 10px; background: rgba(96, 165, 250, 0.04); }
.ap-spinner { width: 18px; height: 18px; border: 2px solid rgba(148, 163, 184, 0.12); border-top-color: var(--graph); border-radius: 50%; animation: spin 0.8s linear infinite; }
.ap-text { color: var(--muted); font-size: 12px; }
.ap-model { margin-left: auto; color: var(--faint); font-family: 'SF Mono', Menlo, monospace; font-size: 10px; }
.parse-summary { display: grid; grid-template-columns: repeat(3, 1fr); gap: 8px; }
.parse-stat { padding: 12px; border: 1px solid rgba(148, 163, 184, 0.08); border-radius: 10px; background: var(--panel); strong { display: block; color: var(--graph); font-size: 22px; line-height: 1; } span { color: var(--faint); font-size: 11px; } }
.draft-card { border: 1px solid rgba(148, 163, 184, 0.08); border-radius: 10px; background: var(--panel); overflow: hidden; }
.draft-head { display: flex; align-items: center; gap: 8px; padding: 10px 12px; border-bottom: 1px solid rgba(148, 163, 184, 0.08); background: rgba(96, 165, 250, 0.035); color: var(--ink); font-size: 12px; font-weight: 800; }
.draft-status { margin-left: auto; padding: 2px 6px; border-radius: 4px; background: rgba(251, 191, 36, 0.12); color: var(--gap); font-size: 10px; font-weight: 800; }
.draft-body { padding: 12px; }
.diff-list { display: grid; gap: 8px; }
.diff-item { display: grid; grid-template-columns: 1fr auto; gap: 8px; align-items: center; padding: 10px 12px; border: 1px solid rgba(148, 163, 184, 0.08); border-radius: 9px; background: var(--panel); }
.diff-main { font-size: 12px; font-weight: 800; color: var(--ink); }
.diff-sub { margin-top: 2px; color: var(--faint); font-size: 11px; }
.diff-kind { padding: 2px 6px; border-radius: 4px; font-size: 10px; font-weight: 900; &.auto { background: rgba(74, 222, 128, 0.1); color: var(--good); } &.candidate { background: rgba(251, 191, 36, 0.12); color: var(--gap); } &.missing { background: rgba(248, 113, 113, 0.1); color: var(--danger); } }
.finish-box { padding: 18px; border: 1px solid rgba(74, 222, 128, 0.22); border-radius: 14px; background: rgba(74, 222, 128, 0.055); h3 { margin: 0 0 8px; font-size: 17px; } p { margin: 0; color: var(--muted); font-size: 12px; line-height: 1.6; } }
.evidence-list { display: grid; gap: 8px; margin-top: 12px; }
.evidence-item { padding: 10px 12px; border: 1px solid rgba(148, 163, 184, 0.08); border-radius: 9px; background: var(--panel); color: var(--muted); font-size: 12px; }
@keyframes spin { to { transform: rotate(360deg); } }
.f-sample { color: var(--faint); font-size: 10px; max-width: 140px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
</style>
