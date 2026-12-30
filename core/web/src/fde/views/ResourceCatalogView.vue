<template>
  <section class="dc-page oma-page" :aria-label="pageTitle">
    <!-- =================================================================== -->
    <!-- VIEW 1: EXTERNAL CONNECTIONS (DATA SOURCES, APIS, WEBHOOKS, MCP)    -->
    <!-- =================================================================== -->
    <template v-if="activeView === 'connections'">
      <header class="oma-topbar">
        <div class="oma-title-wrap">
          <h1>外部连接器</h1>
          <span class="oma-count">({{ connectionItems.length }})</span>
          <span class="oma-badge" :class="readyConnectionCount > 0 ? 'ok' : ''">
            {{ readyConnectionCount }} 项在线 · {{ dataConnectionCount }} 数据源 · {{ serviceConnectionCount }} 外部服务
          </span>
        </div>

        <div class="oma-tools">
          <div class="oma-pills" role="tablist" aria-label="外部连接类型筛选">
            <button
              v-for="seg in connectionSegments"
              :key="seg.key"
              type="button"
              role="tab"
              class="oma-pill"
              :class="{ active: connKindFilter === seg.key }"
              :aria-selected="connKindFilter === seg.key"
              @click="connKindFilter = seg.key; pageOffset = 0"
            >
              {{ seg.label }} <b>{{ seg.count }}</b>
            </button>
          </div>

          <select
            v-model="statusFilter"
            class="oma-select"
            aria-label="连接状态筛选"
            @change="pageOffset = 0"
          >
            <option v-for="opt in statusOptions" :key="opt.value" :value="opt.value">
              {{ opt.label }}
            </option>
          </select>

          <label class="oma-search">
            <svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="10" cy="10" r="7" /><path d="m15 15 6 6" /></svg>
            <input
              v-model.trim="searchQuery"
              type="search"
              aria-label="搜索外部连接器"
              placeholder="搜索连接名称、端点或协议…"
              @input="pageOffset = 0"
            />
          </label>

          <button type="button" class="oma-btn" :disabled="catalogLoading" @click="reloadAll">刷新</button>

          <n-dropdown trigger="click" :options="addConnectionOptions" @select="handleAddConnection">
            <button type="button" class="oma-btn primary">＋ 新建连接</button>
          </n-dropdown>
        </div>
      </header>

      <ServiceGapState
        v-if="catalogResult.state !== ServiceStateEnum.Ready && catalogResult.state !== ServiceStateEnum.Loading"
        :state="catalogResult.state"
        :message="catalogResult.message"
        @retry="reloadAll"
      />

      <div v-else class="oma-catalog-body">
        <div v-if="catalogLoading && !connectionItems.length" class="oma-empty" role="status">
          正在读取外部连接器与数据源状态…
        </div>

        <div v-else-if="!filteredConnections.length" class="oma-empty" role="status">
          <strong>{{ connectionItems.length ? '没有匹配当前筛选条件的外部连接' : '当前环境尚未注册外部连接器' }}</strong>
          <span>
            外部连接器集中管理物理数据库、文件影像库与外部系统 API / MCP 端点，凭据只保留托管引用，不进入本体定义。
          </span>
          <div class="empty-actions">
            <button type="button" class="oma-btn primary" @click="handleAddConnection('database')">
              ＋ 接入数据库或文件源
            </button>
            <button type="button" class="oma-btn" @click="handleAddConnection('api')">
              声明外部服务接口
            </button>
          </div>
        </div>

        <template v-else>
          <table class="oma-table dc-fit-table" aria-label="外部连接器列表">
            <thead>
              <tr>
                <th>连接名称 / 类别</th>
                <th>物理端点与实现版本</th>
                <th>凭据与访问边界</th>
                <th>供给规模 / 本体引用</th>
                <th>连通状态</th>
                <th class="num">操作</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="item in pagedConnections"
                :key="item.id"
                tabindex="0"
                @click="openResource(item)"
                @keydown.enter.prevent="openResource(item)"
              >
                <td>
                  <div class="oma-cell-title">
                    <span class="dc-type-badge" :class="item.type">{{ connectionBadgeText(item.type) }}</span>
                    <div class="oma-cell-stack">
                      <strong>{{ item.name }}</strong>
                      <small class="dc-sub">{{ connectionTypeLabel(item.type) }} · {{ item.subtype || 'standard' }}</small>
                    </div>
                  </div>
                </td>
                <td>
                  <div class="oma-cell-stack">
                    <code>{{ implementationLabel(item) }}</code>
                    <small class="dc-sub">{{ item.version ? `v${item.version}` : '版本未声明' }} · {{ item.updated_at || '运行时探测' }}</small>
                  </div>
                </td>
                <td>
                  <div class="oma-cell-stack">
                    <span class="oma-badge">{{ resourceAccessLabel(item) }}</span>
                    <small class="dc-sub">凭据托管 · 密钥不落本体</small>
                  </div>
                </td>
                <td>
                  <div class="oma-cell-stack">
                    <strong>{{ connectionScale(item) }}</strong>
                    <small v-if="item.type === 'data'" class="dc-sub">
                      {{ item.field_count }} 字段 · {{ item.mapped_count }} 已对齐
                    </small>
                    <small v-else class="dc-sub">
                      {{ item.action_refs?.length ? `支撑 ${item.action_refs.length} 项本体行动` : '未被本体行动直接绑定' }}
                    </small>
                  </div>
                </td>
                <td>
                  <span class="oma-badge" :class="statusBadgeClass(item.status)">
                    {{ statusLabel(item.status) }}
                  </span>
                </td>
                <td class="num" @click.stop>
                  <div class="oma-row-actions">
                    <button
                      v-if="item.type === 'data'"
                      type="button"
                      class="oma-btn sm"
                      @click="jumpDatasourceWorkbench(item, 'connect')"
                    >
                      工作台 →
                    </button>
                    <button type="button" class="oma-link-btn" @click="openResource(item)">
                      详情
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>

          <div class="oma-pager-bar">
            <ListPagination
              v-model:offset="pageOffset"
              v-model:limit="pageSize"
              :total="filteredConnections.length"
              label="外部连接器分页"
            />
          </div>
        </template>
      </div>
    </template>

    <!-- =================================================================== -->
    <!-- VIEW 2: ONTOLOGY SUPPLY & WEBHOOK BINDINGS RECONCILIATION           -->
    <!-- =================================================================== -->
    <template v-else-if="activeView === 'bindings'">
      <header class="oma-topbar">
        <div class="oma-title-wrap">
          <h1>本体供数对账</h1>
          <code v-if="ontologyDoc" class="oma-mono">
            {{ ontologyDoc.domain }} v{{ ontologyDoc.active_version || ontologyDoc.version }}
          </code>
          <span class="oma-badge" :class="boundSlotCount === allBindingSlots.length && allBindingSlots.length > 0 ? 'ok' : 'pending'">
            已对账 {{ boundSlotCount }} / {{ allBindingSlots.length }} 个本体槽位
          </span>
        </div>

        <div class="oma-tools">
          <div class="oma-pills" role="tablist" aria-label="本体槽位类别筛选">
            <button
              v-for="tab in bindingTabs"
              :key="tab.key"
              type="button"
              role="tab"
              class="oma-pill"
              :class="{ active: bindingKindFilter === tab.key }"
              :aria-selected="bindingKindFilter === tab.key"
              @click="bindingKindFilter = tab.key; bindingOffset = 0"
            >
              {{ tab.label }} <b>{{ tab.count }}</b>
            </button>
          </div>

          <label class="oma-search">
            <svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="10" cy="10" r="7" /><path d="m15 15 6 6" /></svg>
            <input
              v-model.trim="bindingSearch"
              type="search"
              aria-label="搜索本体供数槽位"
              placeholder="搜索对象、关系、行动或数据集…"
              @input="bindingOffset = 0"
            />
          </label>

          <button type="button" class="oma-btn" :disabled="ontologyLoading || catalogLoading" @click="reloadAll">
            刷新对账
          </button>
        </div>
      </header>

      <p v-if="ontologyError" role="alert" class="dc-banner err">{{ ontologyError }}</p>

      <div class="oma-catalog-body">
        <div v-if="ontologyLoading && !ontologyDoc" class="oma-empty" role="status">
          正在核对生效本体槽位与当前环境物理供给源…
        </div>

        <div v-else-if="!filteredBindingSlots.length" class="oma-empty" role="status">
          <strong>{{ allBindingSlots.length ? '没有匹配筛选条件的本体槽位' : '当前生效本体暂无可对账的对象或关系槽位' }}</strong>
          <span>本体层只定义逻辑对象、关系与受控行动契约；物理数据库表、文件流水线与外部系统回调在此统一对账绑定。</span>
        </div>

        <template v-else>
          <table class="oma-table dc-fit-table" aria-label="本体供数与外部投递对账表">
            <thead>
              <tr>
                <th>本体契约槽位</th>
                <th>槽位类别</th>
                <th>契约约束 / 规模</th>
                <th>当前环境物理供给 / 投递绑定</th>
                <th>对账状态</th>
                <th class="num">操作</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="slot in pagedBindingSlots" :key="slot.uid">
                <td>
                  <div class="oma-cell-title">
                    <OntologyBadge :kind="slot.key" :resource="slot.badgeResource" :size="22" />
                    <div class="oma-cell-stack">
                      <strong>{{ slot.label }}</strong>
                      <code>{{ slot.key }}</code>
                    </div>
                  </div>
                </td>
                <td>
                  <span class="dc-slot-tag">{{ slot.categoryLabel }}</span>
                </td>
                <td>
                  <span class="dc-contract-text">{{ slot.contractSummary }}</span>
                </td>
                <td>
                  <div class="oma-cell-stack">
                    <code v-if="slot.bindingCode">{{ slot.bindingCode }}</code>
                    <span class="dc-binding-note">{{ slot.bindingDetail }}</span>
                  </div>
                </td>
                <td>
                  <span class="oma-badge" :class="slot.statusTone">
                    {{ slot.statusLabel }}
                  </span>
                </td>
                <td class="num">
                  <div class="oma-row-actions">
                    <router-link
                      v-if="slot.supplyTarget"
                      class="oma-btn sm"
                      :to="slot.supplyTarget"
                    >
                      {{ slot.supplyActionLabel }}
                    </router-link>
                    <router-link
                      class="oma-link-btn"
                      :to="slot.ontologyTarget"
                    >
                      契约 ↗
                    </router-link>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>

          <div class="oma-pager-bar">
            <ListPagination
              v-model:offset="bindingOffset"
              v-model:limit="bindingLimit"
              :total="filteredBindingSlots.length"
              label="本体供数对账分页"
            />
          </div>
        </template>
      </div>
    </template>

    <!-- =================================================================== -->
    <!-- VIEW 3: RUNTIME PIPELINE OPERATORS & PARSER PROVIDERS HEALTH        -->
    <!-- =================================================================== -->
    <template v-else>
      <header class="oma-topbar">
        <div class="oma-title-wrap">
          <h1>入图算子探活</h1>
          <span class="oma-count">({{ operatorItems.length }})</span>
          <span class="oma-badge ok">
            {{ readyOperatorCount }} / {{ operatorItems.length }} 算子就绪 · {{ readyProviderCount }} / {{ capabilityProviders.length }} 解析引擎在线
          </span>
        </div>

        <div class="oma-tools">
          <select
            v-model="operatorStatusFilter"
            class="oma-select"
            aria-label="算子状态筛选"
            @change="operatorOffset = 0"
          >
            <option v-for="opt in statusOptions" :key="opt.value" :value="opt.value">
              {{ opt.label }}
            </option>
          </select>

          <label class="oma-search">
            <svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="10" cy="10" r="7" /><path d="m15 15 6 6" /></svg>
            <input
              v-model.trim="operatorSearch"
              type="search"
              aria-label="搜索入图算子"
              placeholder="搜索 OCR、切片、映射或去重算子…"
              @input="operatorOffset = 0"
            />
          </label>

          <button type="button" class="oma-btn" :disabled="catalogLoading || providersLoading" @click="reloadAll">
            刷新探活
          </button>
          <router-link
            class="oma-btn primary"
            :to="{ name: 'CognitiveKnowledgeIntoGraph', query: workspaceQuery(route.query) }"
          >
            打开文档入图流水线 →
          </router-link>
        </div>
      </header>

      <!-- Document Parser & OCR Capability Providers Strip -->
      <section class="dc-providers-strip" aria-label="文档解析与抽取引擎状态">
        <div class="strip-head">
          <strong>底层文档解析引擎</strong>
          <span>供「文档入图流水线」内部调用，不属于业务本体资产</span>
        </div>
        <div v-if="providersLoading" class="strip-muted">正在探测解析引擎…</div>
        <div v-else-if="!capabilityProviders.length" class="strip-muted">当前环境未汇报独立文档解析引擎。</div>
        <div v-else class="provider-chips">
          <div v-for="p in capabilityProviders" :key="p.ref" class="provider-chip">
            <span class="oma-badge" :class="p.state === 'ready' ? 'ok' : 'pending'">
              {{ providerStateLabel(p.state) }}
            </span>
            <strong>{{ providerLabel(p.ref) }}</strong>
            <code>{{ p.ref }}</code>
            <small v-if="p.note">{{ p.note }}</small>
          </div>
        </div>
      </section>

      <div class="oma-catalog-body">
        <div v-if="catalogLoading && !operatorItems.length" class="oma-empty" role="status">
          正在读取内置入图流水线算子…
        </div>
        <div v-else-if="!filteredOperators.length" class="oma-empty" role="status">
          <strong>没有匹配筛选条件的入图算子</strong>
          <span>清空筛选词可查看全部内置流水线算子。</span>
        </div>
        <template v-else>
          <table class="oma-table dc-fit-table" aria-label="内置入图流水线算子列表">
            <thead>
              <tr>
                <th>内置算子名称</th>
                <th>算子类别</th>
                <th>运行时实现引用</th>
                <th>调用边界</th>
                <th>探活状态</th>
                <th class="num">详情</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="item in pagedOperators"
                :key="item.id"
                tabindex="0"
                @click="openResource(item)"
                @keydown.enter.prevent="openResource(item)"
              >
                <td>
                  <strong>{{ item.name }}</strong>
                </td>
                <td>
                  <code>{{ item.subtype || 'pipeline_operator' }}</code>
                </td>
                <td>
                  <code>{{ implementationLabel(item) }}</code>
                </td>
                <td>
                  <span class="oma-badge">{{ resourceAccessLabel(item) }}</span>
                </td>
                <td>
                  <span class="oma-badge" :class="statusBadgeClass(item.status)">
                    {{ statusLabel(item.status) }}
                  </span>
                </td>
                <td class="num" @click.stop>
                  <button type="button" class="oma-link-btn" @click="openResource(item)">查看</button>
                </td>
              </tr>
            </tbody>
          </table>

          <div class="oma-pager-bar">
            <ListPagination
              v-model:offset="operatorOffset"
              v-model:limit="operatorLimit"
              :total="filteredOperators.length"
              label="入图算子分页"
            />
          </div>
        </template>
      </div>
    </template>

    <!-- Connection / Operator Detail Slide-Over Drawer -->
    <n-drawer v-model:show="drawerVisible" :width="'min(680px, 100vw)'" placement="right">
      <n-drawer-content closable>
        <template #header>
          <div class="drawer-title">
            <b>{{ selectedItem?.name || '连接详情' }}</b>
            <code v-if="selectedItem">{{ selectedItem.resource_ref }}</code>
          </div>
        </template>

        <div v-if="selectedItem" class="drawer-content">
          <div class="drawer-status-row">
            <span class="oma-badge" :class="statusBadgeClass(selectedItem.status)">
              {{ statusLabel(selectedItem.status) }}
            </span>
            <span class="oma-badge">{{ connectionTypeLabel(selectedItem.type) }}</span>
          </div>

          <nav class="detail-tabs" aria-label="连接详情页签">
            <button
              v-for="tab in detailTabs"
              :key="tab.key"
              type="button"
              :class="{ active: detailTab === tab.key }"
              @click="detailTab = tab.key"
            >
              {{ tab.label }}
            </button>
          </nav>

          <template v-if="detailTab === 'overview'">
            <dl class="resource-facts">
              <div>
                <dt>连接类别</dt>
                <dd>{{ connectionTypeLabel(selectedItem.type) }} / {{ selectedItem.subtype || 'standard' }}</dd>
              </div>
              <div>
                <dt>实现或端点</dt>
                <dd><code>{{ implementationLabel(selectedItem) }}</code></dd>
              </div>
              <div>
                <dt>安全边界</dt>
                <dd>{{ resourceAccessLabel(selectedItem) }}（凭据托管引用，不进本体）</dd>
              </div>
              <div>
                <dt>探活说明</dt>
                <dd>{{ selectedItem.status_reason || '运行时已登记并在线' }}</dd>
              </div>
            </dl>
          </template>

          <section v-else-if="detailTab === 'connection' || detailTab === 'implementation'" class="drawer-section">
            <header>
              <h2>{{ selectedItem.type === 'data' ? '物理连接配置' : '外部接口契约' }}</h2>
              <span>{{ selectedItem.version ? `v${selectedItem.version}` : '未声明版本' }}</span>
            </header>
            <dl class="resource-facts">
              <div><dt>连接 / 实现</dt><dd><code>{{ implementationLabel(selectedItem) }}</code></dd></div>
              <div><dt>密钥托管</dt><dd>SecretRef 托管引用 · 不暴露明文密钥</dd></div>
              <div><dt>责任团队</dt><dd>{{ selectedItem.owner_ref || '未声明' }}</dd></div>
              <div><dt>当前状态</dt><dd>{{ statusLabel(selectedItem.status) }}</dd></div>
            </dl>
            <div class="detail-actions">
              <button
                v-if="selectedItem.type === 'data'"
                type="button"
                class="oma-btn primary"
                @click="goDataSourceAccess"
              >
                打开数据源接入配置 →
              </button>
              <button type="button" class="oma-btn" @click="reloadAll">重新探活</button>
            </div>
          </section>

          <section v-else-if="detailTab === 'objects'" class="drawer-section">
            <header><h2>已扫描物理表 / 数据对象</h2><span>{{ selectedItem.object_count }}</span></header>
            <div v-if="detailResult.state === ServiceStateEnum.Loading" class="drawer-inline-state"><n-spin size="small" /> 正在加载物理对象…</div>
            <div v-else-if="detailResult.state !== ServiceStateEnum.Ready" class="drawer-inline-state">{{ detailStateLabel }}</div>
            <div v-else-if="detailObjects.length" class="object-list">
              <div v-for="object in objectPage.items" :key="object.name">
                <span><b>{{ object.label || object.name }}</b><small>{{ object.name }}</small></span>
                <em>{{ object.fields.length }} 字段</em>
              </div>
            </div>
            <p v-else class="drawer-inline-state">当前数据源尚未扫描出物理表或数据对象。</p>
            <ListPagination v-bind="objectPage.controls" label="数据源物理对象分页" />
          </section>

          <section v-else-if="detailTab === 'schedule'" class="drawer-section">
            <header><h2>同步与采集调度</h2><span>按数据源过滤</span></header>
            <p class="detail-copy">管理当前数据源的全量、增量与定时同步任务，产出受管支撑数据集供给本体对象。</p>
            <div class="detail-actions">
              <button type="button" class="oma-btn primary" @click="goRuns">查看同步调度 →</button>
            </div>
          </section>

          <section v-else-if="detailTab === 'profile'" class="drawer-section">
            <header><h2>字段质量与元数据画像</h2><span>Schema Profile</span></header>
            <p class="detail-copy">核查源表字段类型、空值率、唯一度与主键候选，监控源端 Schema 漂移。</p>
            <div class="detail-actions">
              <button type="button" class="oma-btn primary" @click="goMetadata">打开元数据画像 →</button>
            </div>
          </section>

          <section v-else class="drawer-section">
            <header>
              <h2>权限与本体绑定引用</h2>
              <span>{{ selectedItem.type === 'data' ? permissionItems.length : selectedItem.action_refs.length }}</span>
            </header>
            <div v-if="selectedItem.type === 'data' && permissionsResult.state === ServiceStateEnum.Loading" class="drawer-inline-state">
              <n-spin size="small" /> 正在加载数据源权限…
            </div>
            <div v-else-if="selectedItem.type === 'data' && permissionsResult.state !== ServiceStateEnum.Ready" class="drawer-inline-state">
              权限服务尚未返回可用投影。
            </div>
            <div v-else-if="selectedItem.type === 'data' && permissionItems.length" class="permission-list">
              <div v-for="permission in permissionPage.items" :key="`${permission.role}-${permission.level}`">
                <b>{{ permission.role }}</b>
                <span>{{ permission.level }}</span>
                <small>{{ permission.expires || '长期有效' }}</small>
              </div>
            </div>
            <div v-else-if="selectedItem.type !== 'data' && selectedItem.action_refs.length" class="permission-list">
              <div v-for="action in actionPage.items" :key="action">
                <b>{{ action }}</b>
                <span>本体受控行动引用</span>
                <small>外部投递绑定</small>
              </div>
            </div>
            <p v-else class="drawer-inline-state">当前连接暂无附加权限策略或本体行动直接引用。</p>
          </section>
        </div>
      </n-drawer-content>
    </n-drawer>

    <!-- Declare External API / MCP Endpoint Modal (Zero-Mock: explicitly marked local draft) -->
    <n-modal
      v-model:show="addModalVisible"
      preset="card"
      title="声明外部服务连接（本地草稿 · 服务端动态注册待实现）"
      class="add-resource-modal"
      style="width: min(540px, 94vw)"
    >
      <div class="add-resource-form">
        <label>
          <span>连接协议</span>
          <n-select v-model:value="addKind" :options="declarationTypeOptions" />
        </label>
        <label>
          <span>连接名称</span>
          <n-input v-model:value="addDraft.name" placeholder="例如：核心信贷额度管控网关" />
        </label>
        <label>
          <span>端点引用</span>
          <n-input v-model:value="addDraft.reference" :placeholder="`${addKind}://service-name@1.0`" />
        </label>
        <label>
          <span>运维责任团队</span>
          <n-input v-model:value="addDraft.owner" placeholder="负责凭据轮换与连通保障的团队" />
        </label>
        <label class="wide">
          <span>连接用途与出网边界</span>
          <n-input
            v-model:value="addDraft.description"
            type="textarea"
            placeholder="说明该外部接口供哪类本体行动或数据核验调用（严禁在此填写明文密钥）"
          />
        </label>
        <p class="pending-note">
          待实现说明：服务端外部 Webhook / MCP 动态持久化接口尚未开放；当前仅保存在本机会话草稿用于规划对账，不会伪装成已在线连接。
        </p>
      </div>
      <template #footer>
        <div class="modal-actions">
          <button type="button" class="oma-btn" @click="addModalVisible = false">取消</button>
          <button type="button" class="oma-btn primary" @click="saveLocalConnectionDraft">保存本地草稿</button>
        </div>
      </template>
    </n-modal>
  </section>
</template>

<script setup lang="ts">
import { NDrawer, NDrawerContent, NDropdown, NInput, NModal, NSelect, NSpin, useMessage } from 'naive-ui'
import { computed, inject, onMounted, reactive, ref, shallowRef, watch, watchEffect } from 'vue'
import { useRoute, useRouter, type RouteLocationRaw } from 'vue-router'
import { getDatasourceDetail, getDatasourcePermissions, requestJson } from '../api/businessMap.api'
import { getBusinessResources } from '../api/businessResource.api'
import { getOntologyDraft, type OntologyDraft } from '../api/ontologyDesign.api'
import ListPagination from '../components/ListPagination.vue'
import OntologyBadge from '../components/OntologyBadge.vue'
import ServiceGapState from '../components/ServiceGapState.vue'
import {
  dataConnectionsDirectoryKey,
  emptyDataConnectionsDirectory,
  isExternalConnectionResource,
  isPipelineOperatorResource,
} from '../composables/dataConnectionsNavigation'
import { useLocalList } from '../composables/useLocalList'
import { workspaceQuery } from '../composables/workspaceQuery'
import {
  ServiceStateEnum,
  type BusinessResourceCatalogContract,
  type BusinessResourceCatalogItem,
  type DatasourceDetailContract,
  type DatasourceObjectContract,
  type DatasourcePermissionContract,
  type DatasourcePermissionsContract,
  type ServiceResult,
} from '../types'

type ActiveView = 'connections' | 'bindings' | 'operators'
type ConnectionKindFilter = 'all' | 'data' | 'service'
type BindingKindFilter = 'all' | 'entity' | 'relation' | 'action'
type ResourceDetailTab =
  | 'overview'
  | 'connection'
  | 'objects'
  | 'schedule'
  | 'profile'
  | 'implementation'
  | 'access'

interface CapabilityProviderItem {
  ref: string
  state: string
  runtime_available: boolean
  sample_available: boolean
  note?: string
}

const route = useRoute()
const router = useRouter()
const message = useMessage()
const navCounts = inject(dataConnectionsDirectoryKey, emptyDataConnectionsDirectory())

const activeView = computed<ActiveView>(() => {
  if (route.query.view === 'bindings') return 'bindings'
  if (route.query.view === 'operators') return 'operators'
  return 'connections'
})

const pageTitle = computed(() => {
  if (activeView.value === 'bindings') return '本体供数对账'
  if (activeView.value === 'operators') return '入图算子探活'
  return '外部连接器'
})

// ── Catalog & Capability Providers State ──
const catalogResult = ref<ServiceResult<BusinessResourceCatalogContract>>({
  state: ServiceStateEnum.Loading,
  data: null,
  message: '',
})
const catalogLoading = ref(true)
const localDrafts = ref<BusinessResourceCatalogItem[]>([])

const capabilityProviders = ref<CapabilityProviderItem[]>([])
const providersLoading = ref(false)

// ── Ontology Draft for Bindings Reconciliation ──
const ontologyDoc = shallowRef<OntologyDraft>()
const ontologyLoading = ref(false)
const ontologyError = ref('')

// ── View 1: External Connections Filters & Paging ──
const connKindFilter = ref<ConnectionKindFilter>('all')
const statusFilter = ref('all')
const searchQuery = ref('')
const pageOffset = ref(0)
const pageSize = ref(20)

// ── View 2: Ontology Bindings Filters & Paging ──
const bindingKindFilter = ref<BindingKindFilter>('all')
const bindingSearch = ref('')
const bindingOffset = ref(0)
const bindingLimit = ref(20)

// ── View 3: Pipeline Operators Filters & Paging ──
const operatorStatusFilter = ref('all')
const operatorSearch = ref('')
const operatorOffset = ref(0)
const operatorLimit = ref(20)

// ── Drawer & Modal State ──
const drawerVisible = ref(false)
const selectedItem = ref<BusinessResourceCatalogItem | null>(null)
const detailTab = ref<ResourceDetailTab>('overview')
const detailResult = ref<ServiceResult<DatasourceDetailContract>>({
  state: ServiceStateEnum.Empty,
  data: null,
  message: '',
})
const permissionsResult = ref<ServiceResult<DatasourcePermissionsContract>>({
  state: ServiceStateEnum.Empty,
  data: null,
  message: '',
})

const addModalVisible = ref(false)
const addKind = ref<'api' | 'mcp'>('api')
const addDraft = reactive({ name: '', reference: '', owner: '', description: '' })

let catalogReqSeq = 0
let detailReqSeq = 0

const addConnectionOptions = [
  { label: '数据库连接（PostgreSQL / MySQL / JDBC）', key: 'database' },
  { label: '文件与影像目录（OSS / 目录采集）', key: 'file' },
  { label: '外部系统接口（REST API / Webhook · 草稿）', key: 'api' },
  { label: '外部 MCP 服务端点（草稿）', key: 'mcp' },
]

const declarationTypeOptions = [
  { label: '外部系统 API / Webhook', value: 'api' },
  { label: '外部 MCP 服务端点', value: 'mcp' },
]

const statusOptions = [
  { label: '全部状态', value: 'all' },
  { label: '可使用', value: 'ready' },
  { label: '准备中', value: 'preparing' },
  { label: '不可用', value: 'unavailable' },
  { label: '异常', value: 'error' },
]

const allCatalogItems = computed(() => [
  ...(catalogResult.value.data?.items ?? []),
  ...localDrafts.value,
])

const connectionItems = computed(() =>
  allCatalogItems.value.filter(item => isExternalConnectionResource(item)),
)

const operatorItems = computed(() =>
  allCatalogItems.value.filter(item => isPipelineOperatorResource(item)),
)

const dataConnectionCount = computed(
  () => connectionItems.value.filter(i => i.type === 'data').length,
)
const serviceConnectionCount = computed(
  () => connectionItems.value.filter(i => i.type === 'api' || i.type === 'mcp').length,
)
const readyConnectionCount = computed(
  () => connectionItems.value.filter(i => i.status === 'ready').length,
)

const connectionSegments = computed(() => [
  { key: 'all' as const, label: '全部', count: connectionItems.value.length },
  { key: 'data' as const, label: '业务数据源', count: dataConnectionCount.value },
  { key: 'service' as const, label: '外部服务接口', count: serviceConnectionCount.value },
])

const filteredConnections = computed(() =>
  connectionItems.value.filter(item => {
    if (connKindFilter.value === 'data' && item.type !== 'data') return false
    if (connKindFilter.value === 'service' && item.type !== 'api' && item.type !== 'mcp') return false
    if (statusFilter.value !== 'all' && item.status !== statusFilter.value) return false
    const q = searchQuery.value.toLowerCase()
    if (!q) return true
    return [
      item.name,
      item.description,
      item.resource_ref,
      item.location,
      item.type,
      item.subtype,
      item.implementation_ref,
    ]
      .filter(Boolean)
      .join(' ')
      .toLowerCase()
      .includes(q)
  }),
)

const pagedConnections = computed(() =>
  filteredConnections.value.slice(pageOffset.value, pageOffset.value + pageSize.value),
)

// ── View 2: Ontology Supply & Action Delivery Slots ──
interface OntologyBindingSlot {
  uid: string
  kind: 'entity' | 'relation' | 'action'
  badgeResource: 'object' | 'relation' | 'action'
  key: string
  label: string
  categoryLabel: string
  contractSummary: string
  bindingCode?: string
  bindingDetail: string
  bound: boolean
  statusLabel: string
  statusTone: 'ok' | 'pending' | ''
  supplyActionLabel?: string
  supplyTarget?: RouteLocationRaw
  ontologyTarget: RouteLocationRaw
}

const allBindingSlots = computed<OntologyBindingSlot[]>(() => {
  const doc = ontologyDoc.value
  if (!doc) return []
  const ctx = workspaceQuery(route.query)
  const slots: OntologyBindingSlot[] = []

  for (const ent of doc.entities ?? []) {
    const src = (ent.data_source || '').trim()
    const hasExternalDataset = Boolean(src)
    const isSample = Boolean(doc.sample_model)
    slots.push({
      uid: `entity:${ent.key}`,
      kind: 'entity',
      badgeResource: 'object',
      key: ent.key,
      label: ent.label || ent.key,
      categoryLabel: '对象供数槽',
      contractSummary: `主键 ${ent.primary_keys?.join(', ') || '—'} · ${ent.properties.length} 项属性`,
      bindingCode: src || undefined,
      bindingDetail: hasExternalDataset
        ? '已绑定支撑数据集 / 源表'
        : isSample
          ? '当前由隔离合成样例供数 · 生产环境需绑定真实数据源'
          : '尚未绑定外部支撑数据集',
      bound: hasExternalDataset,
      statusLabel: hasExternalDataset ? '已绑数据源' : '待绑真实源',
      statusTone: hasExternalDataset ? 'ok' : 'pending',
      supplyActionLabel: '接入源 →',
      supplyTarget: { name: 'CognitiveDataSourceWorkbench', query: { ...ctx, seg: 'connect' } },
      ontologyTarget: { name: 'CognitiveOntologyDesign', query: { ...ctx, category: 'entity', key: ent.key } },
    })
  }

  for (const rel of doc.relations ?? []) {
    const mode = rel.mapping?.mode || 'unconfigured'
    const dataset = rel.mapping?.dataset || rel.mapping?.bridge_entity || ''
    const checked = rel.source_check?.status === 'checked' || mode !== 'unconfigured'
    const modeText: Record<string, string> = {
      direct: '直接边映射',
      foreign_key: '外键直连',
      join_table: '关联中间表',
      backing_object: '承载对象派生',
      api: '外部接口查询',
      manual: '人工核验录入',
      unconfigured: '未配置物理来源映射',
    }
    slots.push({
      uid: `relation:${rel.key}`,
      kind: 'relation',
      badgeResource: 'relation',
      key: rel.key,
      label: rel.label || rel.key,
      categoryLabel: '关系供数槽',
      contractSummary: `${rel.source} → ${rel.target} (${rel.cardinality || 'N:N'})`,
      bindingCode: dataset || undefined,
      bindingDetail: modeText[mode] || mode,
      bound: checked,
      statusLabel: checked ? '映射已声明' : '待配关系源',
      statusTone: checked ? 'ok' : 'pending',
      supplyActionLabel: '关系源 →',
      supplyTarget: { name: 'CognitiveOntologyDesign', query: { ...ctx, category: 'relation', key: rel.key } },
      ontologyTarget: { name: 'CognitiveOntologyDesign', query: { ...ctx, category: 'relation', key: rel.key } },
    })
  }

  for (const act of doc.actions ?? []) {
    const matchedService = connectionItems.value.find(
      item => (item.type === 'api' || item.type === 'mcp') && item.action_refs?.includes(act.key),
    )
    slots.push({
      uid: `action:${act.key}`,
      kind: 'action',
      badgeResource: 'action',
      key: act.key,
      label: act.label || act.key,
      categoryLabel: '行动投递槽',
      contractSummary: `目标 ${act.target_entity} · ${act.requires_approval ? 'L3 审批门禁' : '受控写回'} · ${act.parameters?.length ?? 0} 入参`,
      bindingCode: matchedService?.resource_ref,
      bindingDetail: matchedService
        ? `已关联网关 ${matchedService.name}`
        : '当前写回本地权威账本 · 外部系统 Webhook 绑定待实现',
      bound: Boolean(matchedService),
      statusLabel: matchedService ? '已绑外部服务' : '本地账本 / Webhook 待实现',
      statusTone: matchedService ? 'ok' : '',
      ontologyTarget: { name: 'CognitiveBusinessMap', query: { ...ctx, page: 'actions' } },
    })
  }

  return slots
})

const boundSlotCount = computed(() => allBindingSlots.value.filter(s => s.bound).length)

const bindingTabs = computed(() => [
  { key: 'all' as const, label: '全部槽位', count: allBindingSlots.value.length },
  { key: 'entity' as const, label: '对象供数', count: allBindingSlots.value.filter(s => s.kind === 'entity').length },
  { key: 'relation' as const, label: '关系供数', count: allBindingSlots.value.filter(s => s.kind === 'relation').length },
  { key: 'action' as const, label: '行动投递', count: allBindingSlots.value.filter(s => s.kind === 'action').length },
])

const filteredBindingSlots = computed(() => {
  const q = bindingSearch.value.toLowerCase()
  return allBindingSlots.value.filter(s => {
    if (bindingKindFilter.value !== 'all' && s.kind !== bindingKindFilter.value) return false
    if (!q) return true
    return `${s.label} ${s.key} ${s.contractSummary} ${s.bindingCode || ''} ${s.bindingDetail}`
      .toLowerCase()
      .includes(q)
  })
})

const pagedBindingSlots = computed(() =>
  filteredBindingSlots.value.slice(bindingOffset.value, bindingOffset.value + bindingLimit.value),
)

// ── View 3: Pipeline Operators & Providers ──
const readyOperatorCount = computed(
  () => operatorItems.value.filter(i => i.status === 'ready').length,
)
const readyProviderCount = computed(
  () => capabilityProviders.value.filter(p => p.state === 'ready').length,
)

const filteredOperators = computed(() => {
  const q = operatorSearch.value.toLowerCase()
  return operatorItems.value.filter(item => {
    if (operatorStatusFilter.value !== 'all' && item.status !== operatorStatusFilter.value) return false
    if (!q) return true
    return `${item.name} ${item.subtype || ''} ${item.resource_ref} ${item.implementation_ref || ''}`
      .toLowerCase()
      .includes(q)
  })
})

const pagedOperators = computed(() =>
  filteredOperators.value.slice(operatorOffset.value, operatorOffset.value + operatorLimit.value),
)

// Sync real counts into left functional rail (DataConnectionsNav)
watchEffect(() => {
  if (catalogResult.value.state === ServiceStateEnum.Ready) {
    navCounts.loaded = true
    navCounts.connections = connectionItems.value.length
    navCounts.dataSources = dataConnectionCount.value
    navCounts.operators = operatorItems.value.length
  }
  if (ontologyDoc.value) {
    navCounts.ontologySlots = allBindingSlots.value.length
  }
})

// Support legacy ?type=data / ?type=service deep links cleanly
watch(
  () => route.query.type,
  val => {
    const key = Array.isArray(val) ? val[0] : val
    if (key === 'data' || key === 'service') {
      connKindFilter.value = key
    } else if (key === 'capability') {
      void router.replace({
        name: 'CognitiveResourceCatalog',
        query: { ...workspaceQuery(route.query), view: 'operators' },
      })
    }
  },
  { immediate: true },
)

const detailTabs = computed<Array<{ key: ResourceDetailTab; label: string }>>(() =>
  selectedItem.value?.type === 'data'
    ? [
        { key: 'overview', label: '概览' },
        { key: 'connection', label: '连接配置' },
        { key: 'objects', label: '物理表对象' },
        { key: 'schedule', label: '同步调度' },
        { key: 'profile', label: '质量画像' },
        { key: 'access', label: '权限边界' },
      ]
    : [
        { key: 'overview', label: '概览' },
        { key: 'implementation', label: '端点契约' },
        { key: 'access', label: '本体引用边界' },
      ],
)

const detailObjects = computed<DatasourceObjectContract[]>(
  () => detailResult.value.data?.objects ?? detailResult.value.data?.topics ?? [],
)
const permissionItems = computed<DatasourcePermissionContract[]>(
  () => permissionsResult.value.data?.permissions ?? [],
)
const objectPage = useLocalList(() => detailObjects.value, () => selectedItem.value?.id)
const permissionPage = useLocalList(() => permissionItems.value, () => selectedItem.value?.id)
const actionPage = useLocalList(() => selectedItem.value?.action_refs ?? [], () => selectedItem.value?.id)
const detailStateLabel = computed(() =>
  detailResult.value.state === ServiceStateEnum.Gap
    ? '数据源详情接口尚未返回。'
    : detailResult.value.message || '暂时无法读取数据源详情。',
)

const providerNames: Record<string, string> = {
  'document.extract@1': 'Schema 候选抽取',
  'document.parse@1': '版面文档解析',
  'document.ocr@1': 'OCR 文字识别',
}
function providerLabel(refKey: string): string {
  return providerNames[refKey] || refKey
}
function providerStateLabel(state: string): string {
  if (state === 'ready') return '在线'
  if (state === 'conditional') return '按需启用'
  return '未启用'
}

async function loadCatalog(): Promise<void> {
  const seq = ++catalogReqSeq
  catalogLoading.value = true
  const result = await getBusinessResources()
  if (seq !== catalogReqSeq) return
  catalogResult.value = result
  catalogLoading.value = false
}

async function loadCapabilityProviders(): Promise<void> {
  providersLoading.value = true
  const result = await requestJson<{ providers: CapabilityProviderItem[] }>(
    '/api/cognitive/capabilities/providers',
  )
  capabilityProviders.value =
    result.state === ServiceStateEnum.Ready && result.data ? result.data.providers ?? [] : []
  providersLoading.value = false
}

async function loadOntologyBindings(): Promise<void> {
  ontologyLoading.value = true
  ontologyError.value = ''
  try {
    ontologyDoc.value = await getOntologyDraft()
  } catch (err) {
    ontologyError.value = err instanceof Error ? err.message : '读取当前生效本体失败。'
  } finally {
    ontologyLoading.value = false
  }
}

async function reloadAll(): Promise<void> {
  await Promise.all([loadCatalog(), loadCapabilityProviders(), loadOntologyBindings()])
}

onMounted(() => {
  void reloadAll()
})

async function openResource(item: BusinessResourceCatalogItem): Promise<void> {
  selectedItem.value = item
  detailTab.value = 'overview'
  drawerVisible.value = true
  const seq = ++detailReqSeq
  if (item.type !== 'data' || !item.data_source_id) {
    detailResult.value = { state: ServiceStateEnum.Empty, data: null, message: '' }
    permissionsResult.value = { state: ServiceStateEnum.Empty, data: null, message: '' }
    return
  }
  detailResult.value = { state: ServiceStateEnum.Loading, data: null, message: '' }
  permissionsResult.value = { state: ServiceStateEnum.Loading, data: null, message: '' }
  const [detail, permissions] = await Promise.all([
    getDatasourceDetail(item.data_source_id),
    getDatasourcePermissions(item.data_source_id),
  ])
  if (seq !== detailReqSeq) return
  detailResult.value = detail
  permissionsResult.value = permissions
}

function jumpDatasourceWorkbench(
  item: BusinessResourceCatalogItem,
  seg: 'connect' | 'schedule' | 'profile',
): void {
  const ctx = workspaceQuery(route.query)
  const id = item.data_source_id
  void router.push({
    name: 'CognitiveDataSourceWorkbench',
    query: id ? { ...ctx, datasource_id: id, src: id, seg } : { ...ctx, seg },
  })
}

function workbenchQuery(seg: 'connect' | 'schedule' | 'profile'): Record<string, string> {
  const id = selectedItem.value?.data_source_id
  return id ? { datasource_id: id, src: id, seg } : { seg }
}

function goDataSourceAccess(): void {
  drawerVisible.value = false
  void router.push({ name: 'CognitiveDataSourceWorkbench', query: workbenchQuery('connect') })
}

function goMetadata(): void {
  if (!selectedItem.value?.data_source_id) return
  drawerVisible.value = false
  void router.push({ name: 'CognitiveDataSourceWorkbench', query: workbenchQuery('profile') })
}

function goRuns(): void {
  drawerVisible.value = false
  void router.push({ name: 'CognitiveDataSourceWorkbench', query: workbenchQuery('schedule') })
}

function handleAddConnection(key: string | number): void {
  const selected = String(key)
  const ctx = workspaceQuery(route.query)
  if (selected === 'database' || selected === 'file') {
    selectedItem.value = null
    void router.push({
      name: 'CognitiveDataSourceWorkbench',
      query: { ...ctx, seg: 'connect', add: selected },
    })
    return
  }
  if (selected === 'api' || selected === 'mcp') {
    addKind.value = selected
    Object.assign(addDraft, { name: '', reference: '', owner: '', description: '' })
    addModalVisible.value = true
  }
}

function saveLocalConnectionDraft(): void {
  const name = addDraft.name.trim()
  const reference = addDraft.reference.trim()
  const owner = addDraft.owner.trim()
  if (!name || !reference || !owner) {
    message.warning('请填写连接名称、端点引用和运维责任团队')
    return
  }
  const draft: BusinessResourceCatalogItem = {
    id: `local-${Date.now()}`,
    name,
    description: addDraft.description.trim(),
    type: addKind.value,
    subtype: 'local_draft',
    resource_ref: reference,
    version: reference.split('@')[1] || '0.1',
    status: 'preparing',
    status_reason: '本机规划草稿（服务端动态注册持久化待实现）',
    lifecycle_stage: 'planning',
    owner_ref: owner,
    access_mode: 'restricted',
    access_roles: [],
    implementation_ref: reference,
    action_refs: [],
    sources: ['local_draft'],
    object_count: 0,
    field_count: 0,
    mapped_count: 0,
  }
  localDrafts.value = [draft, ...localDrafts.value.filter(i => i.resource_ref !== reference)]
  addModalVisible.value = false
  message.success('已保存本地连接草稿')
}

function connectionBadgeText(type: string): string {
  if (type === 'data') return 'DB'
  if (type === 'mcp') return 'MCP'
  return 'API'
}

function connectionTypeLabel(type: string): string {
  if (type === 'data') return '业务数据源'
  if (type === 'mcp') return '外部 MCP 服务'
  if (type === 'api') return '外部系统 API'
  return '入图算子'
}

function implementationLabel(item: BusinessResourceCatalogItem): string {
  return item.location || item.connector_ref || item.implementation_ref || item.resource_ref
}

function resourceAccessLabel(item: BusinessResourceCatalogItem): string {
  if (item.access_mode === 'restricted') return '受限凭据访问'
  if (item.access_mode === 'internal') return '平台内部网段'
  return item.access_roles?.length ? `${item.access_roles.length} 角色授权` : '受控连接'
}

function connectionScale(item: BusinessResourceCatalogItem): string {
  if (item.type === 'data') return `${item.object_count} 张物理表 / 对象`
  return item.subtype === 'local_draft' ? '本地规划草稿' : '服务端点连接'
}

function statusLabel(status: string): string {
  if (status === 'ready') return '可使用'
  if (status === 'preparing') return '准备中'
  if (status === 'unavailable') return '不可用'
  if (status === 'error') return '连接异常'
  if (status === 'deprecated') return '已停用'
  return status || '未知'
}

function statusBadgeClass(status: string): string {
  if (status === 'ready') return 'ok'
  if (status === 'preparing' || status === 'unavailable' || status === 'error') return 'pending'
  return ''
}
</script>

<style scoped>
.dc-fit-table {
  width: 100%;
  table-layout: auto !important;
}

.dc-fit-table :is(th, td) {
  padding-inline: 12px !important;
}

.dc-fit-table td.num {
  white-space: nowrap;
}

.dc-fit-table .oma-row-actions {
  flex-wrap: nowrap;
  white-space: nowrap;
}

.dc-sub {
  color: var(--om-sub, #64748b);
  font-size: 11.5px;
}

.dc-type-badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 36px;
  height: 22px;
  padding: 0 6px;
  border-radius: 5px;
  font: 700 10.5px/1 var(--om-mono, ui-monospace, SFMono-Regular, monospace);
  border: 1px solid var(--om-border, #e5e9f0);
  background: var(--om-surface-2, #f8fafc);
  color: var(--om-ink-2, #334155);
}

.dc-type-badge.data {
  color: #047857;
  background: rgba(16, 185, 129, 0.1);
  border-color: rgba(16, 185, 129, 0.25);
}

.dc-type-badge.api {
  color: #2563eb;
  background: rgba(37, 99, 235, 0.1);
  border-color: rgba(37, 99, 235, 0.24);
}

.dc-type-badge.mcp {
  color: #4f46e5;
  background: rgba(79, 70, 229, 0.1);
  border-color: rgba(79, 70, 229, 0.24);
}

.dc-slot-tag {
  display: inline-flex;
  padding: 2px 7px;
  border-radius: 4px;
  border: 1px solid var(--om-border, #e5e9f0);
  background: var(--om-surface-2, #f8fafc);
  font-size: 11.5px;
  font-weight: 560;
  color: var(--om-ink-2, #334155);
  white-space: nowrap;
}

.dc-contract-text {
  font-size: 12.5px;
  color: var(--om-ink-2, #334155);
  font-variant-numeric: tabular-nums;
}

.dc-binding-note {
  font-size: 12px;
  color: var(--om-sub, #64748b);
}

.dc-banner {
  margin: 0;
  padding: 10px 20px;
  border-bottom: 1px solid var(--om-border, #e5e9f0);
  font-size: 12.5px;
}

.dc-banner.err {
  color: #dc2626;
  background: rgba(220, 38, 38, 0.06);
}

.empty-actions {
  display: inline-flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 4px;
}

/* View 3: Document Parser Providers Strip */
.dc-providers-strip {
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 12px 20px;
  border-bottom: 1px solid var(--om-border, #e5e9f0);
  background: var(--om-surface-2, #f8fafc);
}

.strip-head {
  display: flex;
  align-items: baseline;
  flex-wrap: wrap;
  gap: 10px;
}

.strip-head strong {
  font-size: 12.5px;
  font-weight: 650;
  color: var(--om-ink, #0f172a);
}

.strip-head span,
.strip-muted {
  font-size: 11.5px;
  color: var(--om-sub, #64748b);
}

.provider-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.provider-chip {
  display: inline-flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 7px;
  padding: 6px 10px;
  border-radius: 6px;
  border: 1px solid var(--om-border, #e5e9f0);
  background: var(--om-surface, #ffffff);
  font-size: 12px;
}

.provider-chip code {
  font: 11px var(--om-mono, ui-monospace, SFMono-Regular, monospace);
  color: var(--om-sub, #64748b);
}

.provider-chip small {
  font-size: 11px;
  color: var(--om-sub, #64748b);
}

/* Drawer & Modal */
.drawer-title {
  display: grid;
  gap: 2px;
}

.drawer-title b {
  font-size: 15px;
  color: var(--ink, #0f172a);
}

.drawer-title code {
  font-size: 11.5px;
  color: var(--muted, #64748b);
}

.drawer-content {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.drawer-status-row {
  display: flex;
  align-items: center;
  gap: 8px;
}

.detail-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  padding-bottom: 10px;
  border-bottom: 1px solid var(--line, #e5e7eb);
}

.detail-tabs button {
  height: 30px;
  padding: 0 11px;
  border: 1px solid var(--line, #e5e7eb);
  border-radius: 6px;
  background: transparent;
  color: var(--muted, #64748b);
  font-size: 12.5px;
  font-weight: 560;
  cursor: pointer;
}

.detail-tabs button.active {
  border-color: #2563eb;
  background: rgba(37, 99, 235, 0.08);
  color: #2563eb;
  font-weight: 640;
}

.resource-facts {
  margin: 0;
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.resource-facts div {
  padding: 10px 12px;
  border: 1px solid var(--line, #e5e7eb);
  border-radius: 8px;
}

.resource-facts dt {
  font-size: 11px;
  color: var(--muted, #64748b);
  margin-bottom: 4px;
}

.resource-facts dd {
  margin: 0;
  font-size: 12.5px;
  font-weight: 580;
  overflow-wrap: anywhere;
}

.drawer-section {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.drawer-section header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.drawer-section h2 {
  margin: 0;
  font-size: 13.5px;
  font-weight: 650;
}

.drawer-section header span {
  font-size: 12px;
  color: var(--muted, #64748b);
}

.detail-copy,
.drawer-inline-state {
  margin: 0;
  font-size: 12.5px;
  color: var(--muted, #64748b);
  line-height: 1.5;
}

.detail-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.object-list,
.permission-list {
  display: flex;
  flex-direction: column;
  border: 1px solid var(--line, #e5e7eb);
  border-radius: 8px;
  overflow: hidden;
}

.object-list > div,
.permission-list > div {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  padding: 9px 12px;
  border-bottom: 1px solid var(--line, #e5e7eb);
  font-size: 12.5px;
}

.object-list > div:last-child,
.permission-list > div:last-child {
  border-bottom: 0;
}

.object-list small,
.permission-list small {
  display: block;
  font-size: 11px;
  color: var(--muted, #64748b);
}

.add-resource-form {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 12px;
}

.add-resource-form label {
  display: grid;
  gap: 6px;
  font-size: 12.5px;
  font-weight: 560;
}

.add-resource-form label.wide,
.pending-note {
  grid-column: 1 / -1;
}

.pending-note {
  margin: 0;
  padding: 8px 10px;
  border-radius: 6px;
  border: 1px dashed rgba(217, 119, 6, 0.45);
  background: rgba(245, 158, 11, 0.08);
  color: #b45309;
  font-size: 12px;
  line-height: 1.45;
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
}
</style>
