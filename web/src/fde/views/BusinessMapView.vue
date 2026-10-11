<template>
  <section class="business-map-page">
    <main class="business-map-main">
      <!-- 总览 -->
      <section v-if="activePage === 'overview'" class="subpage overview-subpage">
        <h1 class="ov-page-title">企业本体</h1>
        <p class="ov-page-sub">企业本体是对象、关系、Journey、规则和证据的统一语义底座。「语义地图」是它的全局视图，「底座图谱」展示元模型构件如何支撑这些业务定义。</p>
        <div class="sub-tabs">
          <button :class="['sub-tab', { active: overviewSub === 'biz' }]" @click="switchOverviewSub('biz')">语义地图</button>
          <button :class="['sub-tab', { active: overviewSub === 'base' }]" @click="switchOverviewSub('base')">底座图谱</button>
        </div>

        <nav class="definition-toolbar" aria-label="本体定义目录">
          <span class="definition-toolbar-label">定义目录</span>
          <router-link class="definition-toolbar-home" :to="{ name: 'CognitiveOntologyDefinitionLibrary' }">定义库总览</router-link>
          <router-link :to="{ name: 'CognitiveBusinessMap', query: { page: 'entities' } }">对象列表</router-link>
          <router-link :to="{ name: 'CognitiveBusinessMap', query: { page: 'relations' } }">关系列表</router-link>
          <router-link :to="{ name: 'CognitiveBusinessMap', query: { page: 'logic' } }">Logic 列表</router-link>
          <router-link :to="{ name: 'CognitiveBusinessMap', query: { page: 'actions' } }">Action 列表</router-link>
          <router-link class="definition-toolbar-journey" :to="{ name: 'CognitiveJourneyDefinitions' }">Journey 定义</router-link>
          <span class="definition-toolbar-spacer" aria-hidden="true"></span>
          <router-link class="definition-toolbar-secondary" :to="{ name: 'CognitiveCreateRelation' }">新建关系</router-link>
          <router-link class="definition-toolbar-primary" :to="{ name: 'CognitiveCreateEntity' }">＋ 新建对象</router-link>
        </nav>

        <div v-if="overviewSub === 'biz'" class="fg-graph-sec">
          <ServiceGapState
            v-if="bizGraphResult.state !== ServiceStateEnum.Ready"
            :state="bizGraphResult.state"
            :message="bizGraphResult.message"
            @retry="loadBizGraph" />
          <template v-else>
            <div class="fg-graph-head">
              <div>
                <h2>业务对象实例图谱</h2>
                <p>实例级视图：已建对象实例按业务关系连成网。蓝实线=关系，橙虚线=数据源供给，红虚线=待补缺口。拖动节点重排、滚轮缩放、悬停高亮邻接。</p>
              </div>
            </div>
            <div ref="bizBoardRef" class="fg-board">
              <span class="fg-hint">拖动 · 滚轮缩放 · 悬停高亮</span>
              <svg ref="bizSvgRef" class="fg-svg"></svg>
              <!-- 节点点击卡片 -->
              <div v-if="selectedNodeCard" class="node-card" :style="{ left: nodeCardPos.x + 'px', top: nodeCardPos.y + 'px' }">
                <button class="node-card-close" @click="selectedNodeCard = null">×</button>
                <div class="node-card-label">{{ selectedNodeCard.label }}</div>
                <div class="node-card-meta">
                  <span v-if="selectedNodeCard.domain">{{ selectedNodeCard.domain }}</span>
                  <span v-if="selectedNodeCard.health" :class="['nc-health', selectedNodeCard.health]">{{ selectedNodeCard.health === 'good' ? '正常' : selectedNodeCard.health === 'gap' ? '待补' : '缺失' }}</span>
                  <span class="nc-type">{{ selectedNodeCard.type === 'entity' ? '对象' : selectedNodeCard.type === 'source' ? '数据源' : '分类' }}</span>
                </div>
                <button v-if="selectedNodeCard.type === 'entity' && selectedNodeCard.entityType" class="node-card-enter" @click="openEntity(selectedNodeCard.entityType!)">进入详情 →</button>
              </div>
            </div>
            <div class="fg-legend">
              <span class="fg-lg"><span class="fg-lg-box" style="background:rgba(181,122,78,.2);border:1px solid #2563EB"></span>实体对象（健康）</span>
              <span class="fg-lg"><span class="fg-lg-box" style="background:rgba(224,148,75,.2);border:1px solid #E0944B"></span>实体对象（待补）</span>
              <span class="fg-lg"><span class="fg-lg-box" style="background:rgba(127,140,141,.2);border:1px solid #7F8C8D"></span>实体对象（缺失）</span>
              <span class="fg-lg"><span class="fg-lg-box" style="background:rgba(224,148,75,.2);border:1px solid #f59e0b"></span>数据源</span>
              <span class="fg-lg"><span class="fg-lg-box" style="background:rgba(168,155,140,.22);border:1px solid #9CA3AF;transform:rotate(45deg)"></span>分类对象</span>
              <span class="fg-lg"><span class="fg-lg-line" style="background:#2563EB"></span>关系</span>
              <span class="fg-lg"><span class="fg-lg-line" style="background:#f59e0b"></span>供给</span>
              <span class="fg-lg"><span class="fg-lg-line" style="background:#9CA3AF"></span>归类</span>
              <span class="fg-lg"><span class="fg-lg-line" style="background:#DC2626"></span>缺口</span>
            </div>
            <div class="semantic-entry-strip" aria-label="认知语义入口">
              <span class="semantic-entry-label">地图还连接</span>
              <router-link :to="{ name: 'CognitiveProjects' }"><i class="semantic-dot journey" />Journey · 项目推进</router-link>
              <router-link :to="{ name: 'CognitiveJourneyDefinitions' }"><i class="semantic-dot journey" />Journey · 定义目录</router-link>
              <router-link :to="{ name: 'CognitiveBusinessMap', query: { page: 'logic' } }"><i class="semantic-dot rule" />规则 · Logic / Policy</router-link>
              <router-link :to="{ name: 'CognitiveLineage' }"><i class="semantic-dot evidence" />证据 · 来源与溯源</router-link>
              <router-link :to="{ name: 'CognitiveEnterpriseOntologyLibrary' }"><i class="semantic-dot asset" />项目引用 · 企业资产</router-link>
            </div>
          </template>
        </div>

        <div v-if="overviewSub === 'base'" class="fg-graph-sec">
          <div class="fg-graph-head">
            <div>
              <h2>元模型骨架 · 底座图谱</h2>
              <p>元模型底座定义 Object、Property、Relation、Function、Logic、Policy、Action、Journey、Event 和 Evidence 如何连接，决定业务对象如何被判断、推进和追溯。实线是结构关系，虚线是引用或约束关系。拖动节点重排、滚轮缩放、悬停高亮邻接。</p>
            </div>
          </div>
          <div ref="baseBoardRef" class="fg-board">
            <span class="fg-hint">拖动 · 滚轮缩放 · 悬停高亮</span>
            <svg ref="baseSvgRef" class="fg-svg"></svg>
          </div>
          <div class="fg-legend">
            <span class="fg-lg"><span class="fg-lg-line" style="background:#2563EB"></span>骨架三件套 (entity_type/property/relation)</span>
            <span class="fg-lg"><span class="fg-lg-line" style="background:#9CA3AF"></span>可执行 (function/logic/policy/action/journey)</span>
            <span class="fg-lg"><span class="fg-lg-line" style="background:#E0944B"></span>接缝演化 (source_binding/event_type/hypothesis)</span>
            <span class="fg-lg"><span class="fg-lg-line" style="background:#7F8C8D"></span>治理版本 (interface/model_version)</span>
            <span class="fg-lg"><span class="fg-lg-line" style="background:repeating-linear-gradient(90deg,#7F8C8D 0,#7F8C8D 4px,transparent 4px,transparent 8px)"></span>实线=结构 · 虚线=引用</span>
          </div>
        </div>
      </section>

      <!-- 分类 -->
      <section v-else-if="activePage === 'category'" class="subpage">
        <div class="subpage-head">
          <div class="page-head">
            <div>
              <h1 class="page-title">分类</h1>
              <p class="page-subtitle">分类是 Data 层的受控对象——和 EntityDef/RelationDef 同级，定义"类是什么、边界在哪"。每个分类是知识对象：定义、包含/排除边界、正反例、归类规则。归类规则挂为 LogicDef、挂载回流是 ActionDef，三样一体维护。</p>
            </div>
          </div>
        </div>
        <ServiceGapState
          v-if="catTreeResult.state !== ServiceStateEnum.Ready"
          :state="catTreeResult.state"
          :message="catTreeResult.message"
          @retry="loadCategoryTree" />
        <div v-else class="cat-layout">
          <aside class="cat-panel">
            <div class="cat-panel-head"><span>分类树</span></div>
            <div class="cat-panel-body">
              <template v-for="group in catTreeResult.data!.items" :key="group.id">
                <div class="cat-node" @click="selectCategory(group.id)">
                  {{ group.name }} <span class="cat-cnt">{{ group.count }}</span>
                </div>
                <div
                  v-for="child in (group.children ?? [])"
                  :key="child.id"
                  :class="['cat-node', 'child', { active: selectedCatId === child.id }]"
                  @click="selectCategory(child.id)">
                  {{ child.name }} <span class="cat-cnt">{{ child.count }}</span>
                </div>
              </template>
            </div>
          </aside>
          <section class="cat-detail">
            <ServiceGapState
              v-if="catDetailResult.state !== ServiceStateEnum.Ready"
              :state="catDetailResult.state"
              :message="catDetailResult.message"
              @retry="loadCategoryDetail" />
            <template v-else-if="catDetailResult.data">
              <div class="cd-head">
                <span class="cd-path">{{ catDetailResult.data.path }}</span>
                <span class="cd-name">{{ catDetailResult.data.name }}</span>
                <span class="cd-supply-chip">{{ catDetailResult.data.supply }}</span>
                <span class="cd-exclusive">{{ catDetailResult.data.exclusive ? '互斥' : '多标签' }}</span>
              </div>
              <div class="cd-id">{{ catDetailResult.data.id }}</div>

              <!-- Data · 属性 -->
              <div class="cd-sec attr">
                <div class="cd-sec-head">
                  <span class="cd-sec-tag">Data</span>
                  <span class="cd-sec-title">对象属性</span>
                </div>
                <div class="cd-def">{{ catDetailResult.data.definition || '—' }}</div>
                <div class="cd-kv">
                  <div class="cd-kv-item">
                    <div class="cd-kv-label">包含（命中归入）</div>
                    <div class="cd-kv-value">
                      <div class="cd-chips">
                        <span v-for="w in catDetailResult.data.boundary.includes" :key="w" class="chip">{{ w }}</span>
                        <span v-if="!catDetailResult.data.boundary.includes.length" class="cd-empty-inline">—</span>
                      </div>
                    </div>
                  </div>
                  <div class="cd-kv-item">
                    <div class="cd-kv-label">排除（不收）</div>
                    <div class="cd-kv-value">
                      <div class="cd-chips">
                        <span v-for="w in catDetailResult.data.boundary.excludes" :key="w" class="chip alias">{{ w }}</span>
                        <span v-if="!catDetailResult.data.boundary.excludes.length" class="cd-empty-inline">—</span>
                      </div>
                    </div>
                  </div>
                  <div class="cd-kv-item">
                    <div class="cd-kv-label">正例</div>
                    <div class="cd-kv-value">
                      <div class="cd-chips">
                        <span v-for="w in catDetailResult.data.examples.positive" :key="w" class="chip">{{ w }}</span>
                        <span v-if="!catDetailResult.data.examples.positive.length" class="cd-empty-inline">—</span>
                      </div>
                    </div>
                  </div>
                  <div class="cd-kv-item">
                    <div class="cd-kv-label">反例</div>
                    <div class="cd-kv-value">
                      <div class="cd-chips">
                        <span v-for="w in catDetailResult.data.examples.negative" :key="w" class="chip alias">{{ w }}</span>
                        <span v-if="!catDetailResult.data.examples.negative.length" class="cd-empty-inline">—</span>
                      </div>
                    </div>
                  </div>
                </div>
              </div>

              <!-- Relation -->
              <div class="cd-sec rel">
                <div class="cd-sec-head">
                  <span class="cd-sec-tag">Relation</span>
                  <span class="cd-sec-title">关系</span>
                  <span class="cd-sec-count">{{ catDetailResult.data.relations.length }} 条</span>
                </div>
                <div v-for="rel in catDetailResult.data.relations" :key="`${rel.source}-${rel.arrow}-${rel.target}`" class="cd-rel">
                  <span class="cd-rel-src">{{ rel.source }}</span>
                  <span class="cd-rel-arrow">──[{{ rel.arrow }}]──→</span>
                  <span class="cd-rel-tgt">{{ rel.target }}</span>
                  <span class="cd-rel-desc">{{ rel.description }}</span>
                </div>
                <div v-if="!catDetailResult.data.relations.length" class="cd-empty-box">暂无关系定义</div>
              </div>

              <!-- Logic · 归类规则 -->
              <div class="cd-sec logic">
                <div class="cd-sec-head">
                  <span class="cd-sec-tag">Logic</span>
                  <span class="cd-sec-title">归类规则 · LogicDef</span>
                  <span class="cd-sec-count">{{ catDetailResult.data.membership_logic.resolution === 'reasoning' ? 'AI 判定' : '规则判定' }}</span>
                </div>
                <div class="cd-logic-intent">{{ catDetailResult.data.membership_logic.intent || '—' }}</div>
                <div class="cd-kv">
                  <div class="cd-kv-item"><div class="cd-kv-label">判定力度</div><div class="cd-kv-value">{{ catDetailResult.data.membership_logic.strength }}</div></div>
                  <div class="cd-kv-item"><div class="cd-kv-label">优先级</div><div class="cd-kv-value">{{ catDetailResult.data.membership_logic.priority }}</div></div>
                  <div class="cd-kv-item"><div class="cd-kv-label">证据要求</div><div class="cd-kv-value">{{ catDetailResult.data.membership_logic.evidence_required ? '必留原文片段' : '不要求' }}</div></div>
                  <div class="cd-kv-item"><div class="cd-kv-label">互斥</div><div class="cd-kv-value">{{ catDetailResult.data.exclusive ? '是（同级只选一个）' : '否（可多标签）' }}</div></div>
                </div>
                <div class="cd-kw">
                  <b>命中</b> 文件名包含 <span class="cd-kw-hit">{{ catDetailResult.data.membership_logic.keyword_hit.join('、') || '—' }}</span><br>
                  <b>排除</b> 文件名包含 <span class="cd-kw-exc">{{ catDetailResult.data.membership_logic.keyword_exclude.join('、') || '—' }}</span>
                  <template v-if="catDetailResult.data.membership_logic.doc_no_pattern"><br><b>文号</b> <span class="cd-kw-doc">{{ catDetailResult.data.membership_logic.doc_no_pattern }}</span></template>
                </div>
                <div class="cd-classify-status">
                  <div class="cd-kv-label">归类实况 · 已归类 {{ catDetailResult.data.classified.length }} · 待定 {{ catDetailResult.data.pending.length }}</div>
                  <div class="cd-chips">
                    <span v-for="c in catDetailResult.data.classified" :key="c.name" class="chip">{{ c.name }}</span>
                    <span v-if="!catDetailResult.data.classified.length" class="cd-empty-inline">暂无已归类实例</span>
                  </div>
                  <div v-for="p in catDetailResult.data.pending" :key="p.item" class="cd-pending-row">
                    <span class="cd-pending-item">{{ p.item }}</span>
                    <span class="cd-pending-reason">{{ p.reason }}</span>
                    <span class="cd-pending-conf">{{ p.confidence }}</span>
                  </div>
                </div>
              </div>

              <!-- Action · 挂载行动 -->
              <div class="cd-sec action">
                <div class="cd-sec-head">
                  <span class="cd-sec-tag">Action</span>
                  <span class="cd-sec-title">挂载行动 · ActionDef</span>
                  <span class="cd-sec-count">{{ catDetailResult.data.actions.length }} 个</span>
                </div>
                <div v-for="a in catDetailResult.data.actions" :key="a.name" class="cd-action">
                  <span class="cd-action-name">{{ a.name }}</span>
                  <span class="cd-action-trig">{{ a.mount }} · {{ a.trigger }}</span>
                  <span :class="['cd-action-st', a.status]">{{ a.status === 'active' ? '已挂载' : '草稿' }}</span>
                </div>
                <div v-if="!catDetailResult.data.actions.length" class="cd-empty-box">尚未挂载 ActionDef</div>
              </div>

              <!-- 飞轮 -->
              <div v-if="catDetailResult.data.flywheel_hint" class="cd-flywheel">
                <b>飞轮</b> {{ catDetailResult.data.flywheel_hint }}
              </div>
            </template>
          </section>
        </div>
      </section>

      <!-- 对象 -->
      <section v-else-if="activePage === 'entities'" class="subpage">
        <div class="subpage-head">
          <div class="page-head">
            <div>
              <h1 class="page-title">
                对象定义 <span class="title-count">{{ entityCount }}</span>
                <span v-if="entitiesResult.state === ServiceStateEnum.Ready && entitiesResult.data" class="state-strip">
                  <span v-for="item in lifecycleSummary" :key="item.state" :class="['state-chip', item.copy]">
                    {{ item.state }}（{{ item.count }}）
                  </span>
                </span>
              </h1>
              <p class="page-subtitle">对象定义业务世界的本源。这里管理 EntityType 级成熟度；实例业务阶段由 business_state 表达。</p>
            </div>
            <div class="page-actions">
              <n-button class="filter-action" secondary @click="router.push({ name: 'CognitiveObjectExplorer' })">对象浏览</n-button>
              <n-button class="filter-action" type="primary" @click="router.push({ name: 'CognitiveCreateEntity' })">+ 创建对象</n-button>
            </div>
          </div>
          <div class="filter-row">
            <n-input v-model:value="entityKeyword" class="filter-search" clearable placeholder="搜索对象名称..." />
            <n-select v-model:value="selectedDomain" class="filter-select" :options="domainOptions" />
            <n-select v-model:value="selectedLifecycle" class="filter-select" :options="lifecycleOptions" />
          </div>
        </div>
        <ServiceGapState
          v-if="entitiesResult.state !== ServiceStateEnum.Ready || !entitiesResult.data"
          :state="entitiesResult.state"
          :message="entitiesResult.message"
          @retry="loadEntities" />
        <template v-else>
          <table class="index-table object-table">
            <thead>
              <tr><th>对象定义</th><th>域</th><th>生命周期</th><th>属性 / 关系</th><th>来源</th><th>操作</th></tr>
            </thead>
            <tbody>
              <tr v-for="entity in displayedEntities" :key="entity.name" @click="openEntity(entity.name)">
                <td>
                  <span class="table-name">{{ entity.alias || entity.name }}</span>
                  <span class="table-alias">{{ entity.name }}</span>
                  <div v-if="entity.description" class="table-desc">{{ entity.description }}</div>
                </td>
                <td>{{ getSemanticLabel(entity.domain_label) }}</td>
                <td><span :class="['table-tag', entity.lifecycle_state || 'missing']">{{ getSemanticLabel(entity.lifecycle_label) }}</span></td>
                <td>{{ entity.property_count }} / {{ entity.relation_count }}</td>
                <td>
                  <div v-if="getEntitySources(entity).length" class="source-list">
                    <span v-for="source in getEntitySources(entity)" :key="source" class="source-chip">{{ source }}</span>
                  </div>
                  <span v-else class="table-muted">—</span>
                </td>
                <td class="object-actions" @click.stop>
                  <button type="button" class="object-action primary" @click="openEntity(entity.name)">浏览实例</button>
                  <button type="button" class="object-action" @click="editEntity(entity.name)">编辑定义</button>
                </td>
              </tr>
            </tbody>
          </table>
          <div v-if="!displayedEntities.length" class="empty-hint">没有匹配对象</div>
          <ListPagination
            v-model:offset="entityPg.offset.value"
            v-model:limit="entityPg.limit.value"
            :total="entityPg.total.value" />
        </template>
      </section>

      <!-- 关系 -->
      <section v-else-if="activePage === 'relations'" class="subpage">
        <div class="subpage-head">
          <div class="page-head">
            <div>
              <h1 class="page-title">关系定义 <span class="title-count">{{ relationCount }}</span></h1>
              <p class="page-subtitle">关系直接创建完整连接定义：基础信息、左右对象、FK 或 M:N 结构来源一次完成。</p>
            </div>
            <n-button class="filter-action" type="primary" @click="router.push({ name: 'CognitiveCreateRelation' })">+ 创建关系</n-button>
          </div>
          <div class="filter-row">
            <n-input v-model:value="relationKeyword" class="filter-search" clearable placeholder="搜索关系..." />
            <n-select v-model:value="selectedRelationMode" class="filter-select" :options="relationModeOptions" />
          </div>
        </div>
        <ServiceGapState
          v-if="relationsResult.state !== ServiceStateEnum.Ready || !relationsResult.data"
          :state="relationsResult.state"
          :message="relationsResult.message"
          @retry="loadRelations" />
        <template v-else>
          <div class="rel-list-col">
            <table class="index-table relation-index-table">
              <thead><tr><th>关系</th><th>源 → 目标</th><th>基数</th><th>发现模式</th></tr></thead>
              <tbody>
                <tr
                  v-for="relation in (relationsResult.data.items ?? [])"
                  :key="`${relation.source}-${relation.name}-${relation.target}`"
                  :class="{ selected: selectedRelationKey === getRelationKey(relation) }"
                  @click="selectRelation(relation)">
                  <td>
                    <span class="table-name">{{ getRelationLabelGap(relation.name, '缺少关系中文名') }}</span>
                  </td>
                  <td>
                    <span>{{ getRelationLabelGap(relation.source, '缺少源对象中文名') }}</span>
                    <span class="relation-arrow">→</span>
                    <span>{{ getRelationLabelGap(relation.target, '缺少目标对象中文名') }}</span>
                  </td>
                  <td>{{ relation.cardinality }}</td>
                  <td><span :class="['table-tag', relation.discovery_mode]">{{ getRelationLabelGap(relation.discovery_mode_label, '缺少发现模式中文名') }}</span></td>
                </tr>
              </tbody>
            </table>
            <div v-if="!relationsResult.data.items.length" class="empty-hint">没有匹配关系</div>
            <ListPagination
              v-model:offset="relationPg.offset.value"
              v-model:limit="relationPg.limit.value"
              :total="relationPg.total.value" />
          </div>

          <n-drawer v-model:show="relationDetailVisible" :width="460" placement="right">
            <n-drawer-content :title="getRelationLabelGap(selectedRelation?.name, '关系详情')" closable>
              <section v-if="selectedRelation" class="rel-detail">
                <div class="detail-top">
                  <div>
                    <div class="detail-kicker">关系详情</div>
                    <h2>{{ getRelationLabelGap(selectedRelation.name, '缺少关系中文名') }}</h2>
                    <p>当前列表接口只返回关系基础索引字段，结构详情与实例样例需要后端详情接口补齐。</p>
                  </div>
                  <span class="readonly-badge">只读查看</span>
                </div>
                <div class="rel-graph">
                  <span class="rel-node">{{ getRelationLabelGap(selectedRelation.source, '缺少源对象中文名') }}</span>
                  <span class="rel-edge">{{ getRelationLabelGap(selectedRelation.name, '缺少关系中文名') }}</span>
                  <span class="rel-node">{{ getRelationLabelGap(selectedRelation.target, '缺少目标对象中文名') }}</span>
                </div>
                <div class="rel-meta-grid">
                  <article class="rel-meta-card"><span>源对象</span><strong>{{ getRelationLabelGap(selectedRelation.source, '缺少源对象中文名') }}</strong></article>
                  <article class="rel-meta-card"><span>目标对象</span><strong>{{ getRelationLabelGap(selectedRelation.target, '缺少目标对象中文名') }}</strong></article>
                  <article class="rel-meta-card"><span>基数</span><strong>{{ selectedRelation.cardinality }}</strong></article>
                  <article class="rel-meta-card"><span>发现模式</span><strong>{{ getRelationLabelGap(selectedRelation.discovery_mode_label, '缺少发现模式中文名') }}</strong></article>
                </div>
                <section class="rel-section">
                  <div class="rel-section-head">
                    <h3>构建结构</h3>
                    <span>FK / M:N 来源</span>
                  </div>
                  <div class="rel-build-grid">
                    <article><span>结构来源</span><p>缺少关系详情接口字段：structure_source / build_mode。</p></article>
                    <article><span>字段映射</span><p>缺少连接键字段：source_primary_key、target_primary_key、foreign_key 或 left_id / right_id。</p></article>
                    <article><span>映射承载</span><p>M:N 缺少 bridge entity 或 uploaded dataset 详情。</p></article>
                    <article><span>Timeline</span><p>缺少 timeline 配置与事件读取接口；不展示为可用能力。</p></article>
                  </div>
                </section>
                <section class="rel-section">
                  <div class="rel-section-head">
                    <h3>属性定义</h3>
                    <span>关系属性</span>
                  </div>
                  <table class="schema-table relation-schema-table">
                    <thead><tr><th>字段</th><th>类型</th><th>说明</th></tr></thead>
                    <tbody>
                      <tr><td>relation.properties</td><td>—</td><td>缺少关系详情接口返回属性定义。</td></tr>
                      <tr><td>ai_usage</td><td>—</td><td>缺少关系在推理、检索、时间线中的用途说明。</td></tr>
                    </tbody>
                  </table>
                </section>
                <section class="rel-section instance-section">
                  <div class="rel-section-head">
                    <h3>样例实例</h3>
                    <span>样例事实</span>
                  </div>
                  <div class="rel-empty-panel">缺少关系详情接口返回实例数、样例事实和证据来源；Web 不根据类型定义或图谱截断结果反推。</div>
                </section>
              </section>
            </n-drawer-content>
          </n-drawer>
        </template>
      </section>

      <!-- 逻辑 -->
      <section v-else-if="activePage === 'logic'" class="subpage logic-subpage">
        <div class="subpage-head">
          <div class="page-head">
            <div>
              <h1 class="page-title">
                逻辑定义 <span class="title-count">{{ logicCount }}</span>
                <span v-if="logicGapCount" class="title-gap-count">待收紧 {{ logicGapCount }}</span>
              </h1>
            <p class="page-subtitle">Logic 只负责判断、约束、推理和底线；纯计算由 Function 承担。Intent 说它该判什么，「禁止推理」说它不许怎么判——两者齐了才算收紧。判定一律三态：命中 / 未命中 / 转人工，证据不足时转人工，不猜。</p>
            </div>
            <n-button class="filter-action" type="primary">+ 沉淀逻辑</n-button>
          </div>
          <div class="filter-row logic-toolbar">
            <n-input v-model:value="logicKeyword" class="filter-search logic-search" clearable placeholder="搜索逻辑、能力、场景、类型..." />
            <n-select v-model:value="selectedLogicGroup" class="filter-select wide" :options="logicGroupOptions" />
            <n-select v-model:value="selectedLogicStatus" class="filter-select" :options="logicStatusOptions" />
            <n-select v-model:value="selectedLogicStrength" class="filter-select" :options="logicStrengthOptions" />
            <n-select v-model:value="selectedLogicGap" class="filter-select" :options="logicGapOptions" />
          </div>
        </div>
        <ServiceGapState
          v-if="logicsResult.state !== ServiceStateEnum.Ready || !logicsResult.data"
          :state="logicsResult.state"
          :message="logicsResult.message"
          @retry="loadLogics" />
        <template v-else>
          <div class="logic-list-panel">
            <div class="logic-list-head"><span>逻辑</span><span>类型</span><span>强度</span><span>状态</span></div>
            <template v-if="groupedLogics.length">
              <template v-for="group in groupedLogics" :key="group.label">
                <div v-if="selectedLogicGroup !== BusinessMapLogicGroupEnum.None" class="logic-group-row">{{ group.label }} · {{ group.items.length }} 条逻辑</div>
                <article
                  v-for="logic in group.items"
                  :key="logic.id"
                  :class="['logic-row', { selected: selectedLogicId === logic.id }]"
                  @click="selectLogic(logic.id)">
                  <div>
                    <div class="logic-name">
                      {{ logic.name }}
                      <span
                        v-if="logic.governance_gap?.length"
                        class="logic-gap-badge"
                        :title="logic.governance_gap.join('；')">⚠ {{ logic.governance_gap.length }}</span>
                    </div>
                    <p class="logic-intent">{{ logic.intent }}</p>
                  </div>
                  <span class="logic-cell">{{ getSemanticLabel(logic.logic_type_label) }}</span>
                  <span v-if="logic.deprecated" class="logic-pill logic-pill-warning">已弃用</span>
                  <span class="logic-pill">{{ getSemanticLabel(logic.strength_label) }}</span>
                  <span class="logic-pill">{{ getSemanticLabel(logic.status_label) }}</span>
                </article>
              </template>
            </template>
            <div v-else class="empty-hint">没有匹配逻辑</div>
            <ListPagination
              v-model:offset="logicPg.offset.value"
              v-model:limit="logicPg.limit.value"
              :total="logicPg.total.value" />
          </div>

          <n-drawer v-model:show="logicDetailVisible" :width="520" placement="right">
            <n-drawer-content :title="selectedLogic?.name ?? '逻辑预览'" closable>
              <template v-if="selectedLogic">
                <div class="logic-preview-head">
                  <div class="logic-meta-row">
                    <span class="logic-pill">{{ getSemanticLabel(selectedLogic.status_label) }}</span>
                    <span class="logic-pill">{{ getSemanticLabel(selectedLogic.strength_label) }}</span>
                    <span class="logic-pill">{{ getSemanticLabel(selectedLogic.logic_type_label) }}</span>
                    <span class="logic-pill">{{ getSemanticLabel(selectedLogic.resolution_label) }}</span>
                  </div>
                  <div v-if="selectedLogic.governance_gap?.length" class="logic-gap-banner">
                    <b>治理缺口 {{ selectedLogic.governance_gap.length }}</b>
                    <span v-for="item in selectedLogic.governance_gap" :key="item">{{ item }}</span>
                  </div>
                </div>
                <div class="logic-preview-body">
                  <section class="logic-block">
                    <div class="logic-block-title">Intent</div>
                    <p class="logic-block-copy">{{ selectedLogic.intent }}</p>
                  </section>
                  <section class="logic-block">
                    <div class="logic-block-title">适用范围</div>
                    <div class="logic-kv-grid">
                      <span>归属能力</span><b>{{ selectedLogic.ability_ref?.label || '未归属能力' }}</b>
                      <span>业务场景</span><b>{{ selectedLogic.scenario }}</b>
                      <span>对象绑定</span><b>{{ getLogicAppliesToText(selectedLogic) }}</b>
                      <span>范围</span><b>{{ selectedLogic.scope }}</b>
                      <span>优先级</span><b>{{ selectedLogic.priority }}</b>
                      <span>冲突处理</span><b>{{ selectedLogic.on_conflict }}</b>
                    </div>
                  </section>
                  <section class="logic-read-write-grid">
                    <div class="logic-block">
                      <div class="logic-block-title">Reads</div>
                      <div class="logic-code-list"><code v-for="item in selectedLogic.reads" :key="item">{{ item }}</code></div>
                    </div>
                    <div class="logic-block">
                      <div class="logic-block-title">Writes</div>
                      <div class="logic-code-list"><code v-for="item in selectedLogic.writes" :key="item">{{ item }}</code></div>
                    </div>
                  </section>
                  <section class="logic-block">
                    <div class="logic-block-title">证据要求</div>
                    <div class="logic-chip-row"><span v-for="item in selectedLogic.evidence_requirements" :key="item" class="logic-chip">{{ item }}</span></div>
                  </section>
                  <!-- 负向下界：Intent 说该判什么，这里说不许怎么判 -->
                  <section class="logic-block logic-block-negative">
                    <div class="logic-block-title negative">禁止推理 · 命中也不许这样推</div>
                    <ul v-if="selectedLogic.prohibitions?.length" class="logic-neg-list">
                      <li v-for="item in selectedLogic.prohibitions" :key="item">{{ item }}</li>
                    </ul>
                    <p v-else class="logic-neg-empty">未声明禁止推理。智能裁决没有负向下界，不能标为可运行。</p>
                  </section>
                  <section class="logic-block">
                    <div class="logic-block-title">边界与反例</div>
                    <div v-if="selectedLogic.boundaries?.length" class="logic-chip-row">
                      <span v-for="item in selectedLogic.boundaries" :key="item" class="logic-chip">{{ item }}</span>
                    </div>
                    <p v-else class="logic-block-copy">未声明反例。</p>
                  </section>
                  <section class="logic-block">
                    <div class="logic-block-title">转人工条件</div>
                    <ul v-if="selectedLogic.review_when?.length" class="logic-review-list">
                      <li v-for="item in selectedLogic.review_when" :key="item">{{ item }}</li>
                    </ul>
                    <p v-else class="logic-block-copy">未声明转人工条件；证据不足时无兜底。</p>
                  </section>
                  <section class="logic-block">
                    <div class="logic-block-title">何时被召回</div>
                    <div class="logic-kv-grid">
                      <span>召回方式</span><b>{{ selectedLogic.retrieval?.always_recall ? '始终进入候选集' : '按线索召回' }}</b>
                      <span>字面线索</span><b>{{ selectedLogic.retrieval?.surface_cues?.join('、') || '—' }}</b>
                      <span>语义检索式</span><b>{{ selectedLogic.retrieval?.semantic_queries?.join(' / ') || '—' }}</b>
                      <span>互斥事理</span><b>{{ selectedLogic.exclusive_with?.join('、') || '无' }}</b>
                    </div>
                    <p class="logic-cue-note">线索命中只决定「是否进入候选」，不构成判定依据。</p>
                  </section>
                </div>
                <div v-if="selectedLogic.logic_type === 'calculation'" class="logic-deprecated-panel">
                  <div class="logic-block-title">已迁移到 FunctionSpec</div>
                  <p class="logic-block-copy">calculation Logic 仅保留兼容读取。纯计算应声明为 FunctionSpec，并由派生属性通过 function_ref 引用；此处不再提供 Logic 试跑。</p>
                </div>
                <div v-else class="logic-test-panel">
                  <div class="logic-block-title">试跑逻辑</div>
                  <n-input
                    v-model:value="logicTestInput"
                    type="textarea"
                    :autosize="{ minRows: 4, maxRows: 8 }"
                    :placeholder="logicTestFocused ? '' : selectedLogic.hint || '输入业务样本，验证逻辑命中和证据要求；当前不写回业务结果。'"
                    @focus="logicTestFocused = true"
                    @blur="logicTestFocused = false" />
                  <div class="logic-action-row logic-test-actions">
                    <n-button type="primary" size="small" :loading="logicDryRunPending" @click="runLogicPreview">运行</n-button>
                    <n-button size="small" data-phase="2">绑定能力/对象</n-button>
                  </div>
                  <div v-if="logicDryRun" class="logic-dry-result">
                    <div class="logic-dry-head">
                      <span :class="['logic-status-pill', logicDryRun.status]">{{ dryStatusLabel(logicDryRun.status) }}</span>
                      <span class="logic-dry-meta">confidence={{ logicDryRun.confidence }} · {{ logicDryRun.resolution }}</span>
                    </div>
                    <p v-if="logicDryRun.status === 'review'" class="logic-review-note">
                      <b>为什么转人工：</b>{{ logicDryRun.review_reason || logicDryRun.explanation || '证据不足，拒绝下结论' }}
                    </p>
                    <div class="logic-result-grid">
                      <div><b>结论</b><p>{{ Object.entries(logicDryRun.result || {}).map(([k, v]) => `${k} = ${v}`).join('；') || '无写回' }}</p></div>
                      <div><b>证据</b><p>{{ logicDryRun.evidence_refs?.join(' · ') || selectedLogic.evidence_requirements[0] || '缺少证据' }}</p></div>
                    </div>
                    <div v-if="logicDryRun.review_flags?.length" class="logic-chip-row">
                      <span v-for="flag in logicDryRun.review_flags" :key="flag" class="logic-chip warn">{{ flag }}</span>
                    </div>
                  </div>
                  <p v-else-if="logicTestResult" class="logic-block-copy">{{ logicTestResult }}</p>
                </div>
              </template>
            </n-drawer-content>
          </n-drawer>

          <div class="note"><b>红线：</b>逻辑不强制挂对象；对象只是关联维度。默认用能力/场景收纳，未归属逻辑保留在「未归属能力」分组，等待试跑或人工整理。</div>
        </template>
      </section>

      <!-- 行动 -->
      <section v-else-if="activePage === 'actions'" class="subpage">
        <div class="subpage-head">
          <div class="page-head">
            <div>
              <h1 class="page-title">行动定义 <span class="title-count">{{ actionCount }}</span></h1>
            </div>
          </div>
          <div class="filter-row">
            <n-input v-model:value="actionKeyword" class="filter-search" clearable placeholder="搜索行动..." />
            <n-select v-model:value="selectedActionStatus" class="filter-select" :options="actionStatusOptions" />
          </div>
        </div>
        <ServiceGapState
          v-if="actionsResult.state !== ServiceStateEnum.Ready || !actionsResult.data"
          :state="actionsResult.state"
          :message="actionsResult.message"
          @retry="loadActions" />
        <template v-else>
          <table class="index-table">
            <thead><tr><th>行动</th><th>目标对象</th><th>绑定 Skill</th><th>状态</th></tr></thead>
            <tbody>
              <tr v-for="action in actionsResult.data.items" :key="action.name">
                <td class="table-name">{{ action.name }}</td>
                <td>{{ action.target_entity }}</td>
                <td>{{ action.skill }}</td>
                <td><span :class="['table-status', action.status === 'bound' ? 'good' : 'bad']">{{ action.status }}</span></td>
              </tr>
            </tbody>
          </table>
          <ListPagination
            v-model:offset="actionPg.offset.value"
            v-model:limit="actionPg.limit.value"
            :total="actionPg.total.value" />
        </template>
      </section>

    </main>
  </section>
</template>
<script setup lang="ts">
import { usePagination } from '@dintal/common'
import type { UsePaginationOffsetReturn } from '@dintal/common'
import { NButton, NDrawer, NDrawerContent, NInput, NSelect } from 'naive-ui'
import { computed, nextTick, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  getBusinessMapActions,
  getBusinessMapEntities,
  getBusinessMapLogics,
  getBusinessMapRelations,
  getCategoryDetail,
  getCategoryTree,
  getInstanceGraph
} from '../api/businessMap.api'
import { runLogicDryRun } from '../api/ruleShelf.api'
import ServiceGapState from '../components/ServiceGapState.vue'
import ListPagination from '../components/ListPagination.vue'
import { useForceGraph, type ForceNode, type ForceLink } from '../composables/useForceGraph'
import {
  ServiceStateEnum,
  BusinessMapLogicGroupEnum,
  type ServiceResult,
  type BusinessMapActionListContract,
  type BusinessMapEntityListContract,
  type BusinessMapLogicContract,
  type BusinessMapLogicGroup,
  type BusinessMapLogicListContract,
  type BusinessMapRelationContract,
  type BusinessMapRelationListContract,
  type CategoryDetailContract,
  type CategoryTreeContract,
  type InstanceGraphContract,
  type LogicDryRunResponseContract
} from '../types'
type BusinessMapPage = 'overview' | 'category' | 'entities' | 'relations' | 'logic' | 'actions'
const definitionPages: BusinessMapPage[] = ['entities', 'relations', 'logic', 'actions']

const router = useRouter()
const route = useRoute()
const requestedPage = String(route.query.page || '') as BusinessMapPage
const activePage = ref<BusinessMapPage>(definitionPages.includes(requestedPage) ? requestedPage : 'overview')
const overviewSub = ref<'biz' | 'base'>('biz')

// ── 总览 Force Graph refs ──
const bizSvgRef = ref<SVGSVGElement | null>(null)
const bizBoardRef = ref<HTMLElement | null>(null)
const baseSvgRef = ref<SVGSVGElement | null>(null)
const baseBoardRef = ref<HTMLElement | null>(null)

// ── 底座图谱静态数据（元模型骨架定义，非 mock） ──
const G_SKELETON = '#2563EB'
const G_EXEC = '#9CA3AF'
const G_SEAM = '#E0944B'
const G_GOV = '#7F8C8D'
const MM_GC: Record<string, string> = { skeleton: G_SKELETON, exec: G_EXEC, seam: G_SEAM, gov: G_GOV }

const MM_NODES_RAW = [
  { id: 'entity_type', label: '对象 Object', g: 'skeleton', s: '业务身份 · 状态载体' },
  { id: 'property', label: '属性 Property', g: 'skeleton', s: '对象的可观察特征' },
  { id: 'relation', label: '关系 Relation', g: 'skeleton', s: '连接两个对象' },
  { id: 'function', label: '函数 Function', g: 'exec', s: '确定性计算' },
  { id: 'logic', label: '逻辑 Logic', g: 'exec', s: '判断与推理闸门' },
  { id: 'policy_pack', label: '治理分组 PolicyPack', g: 'exec', s: 'Logic 发布分组' },
  { id: 'action', label: '行动 Action', g: 'exec', s: '可授权业务改变' },
  { id: 'journey', label: 'Journey', g: 'exec', s: '长任务生命周期' },
  { id: 'event_type', label: '事件 Event', g: 'seam', s: '记录业务变化' },
  { id: 'evidence', label: '证据 Evidence', g: 'seam', s: '支持事实与判断' },
  { id: 'source_binding', label: '来源绑定', g: 'seam', s: '字段或 API → 对象属性' },
  { id: 'model_version', label: '版本 Version', g: 'gov', s: '可回滚演化' }
]
const MM_EDGES_RAW = [
  { f: 'entity_type', t: 'property', l: 'contains', dash: 0 },
  { f: 'relation', t: 'entity_type', l: 'links ×2', dash: 0 },
  { f: 'source_binding', t: 'entity_type', l: 'binds', dash: 0 },
  { f: 'logic', t: 'entity_type', l: 'applies_to', dash: 6 },
  { f: 'policy_pack', t: 'logic', l: 'groups', dash: 6 },
  { f: 'action', t: 'function', l: 'uses', dash: 0 },
  { f: 'action', t: 'logic', l: 'guarded_by', dash: 6 },
  { f: 'journey', t: 'action', l: 'allows', dash: 6 },
  { f: 'journey', t: 'event_type', l: 'advances_on', dash: 0 },
  { f: 'journey', t: 'evidence', l: 'requires', dash: 6 },
  { f: 'event_type', t: 'logic', l: 'triggers', dash: 6 },
  { f: 'event_type', t: 'entity_type', l: 'changes state', dash: 6 },
  { f: 'evidence', t: 'logic', l: 'supports', dash: 6 },
  { f: 'model_version', t: 'entity_type', l: 'versions', dash: 6 }
]

const baseNodes = ref<ForceNode[]>(MM_NODES_RAW.map(n => ({
  id: n.id, label: n.label, type: 'entity' as const, color: MM_GC[n.g] ?? G_SKELETON, r: 26, s: n.s
})))
const baseLinks = ref<ForceLink[]>(MM_EDGES_RAW.map(e => ({
  s: e.f, t: e.t, label: e.l, kind: e.dash ? 'ref' as const : 'rel' as const
})))

// ── 业务图谱 API (uses existing getInstanceGraph) ──
const bizGraphResult = ref<ServiceResult<InstanceGraphContract>>({
  state: ServiceStateEnum.Gap, data: null, message: 'GET /api/cognitive/instance-graph 加载中'
})
const bizNodes = ref<ForceNode[]>([])
const bizLinks = ref<ForceLink[]>([])

function mapInstanceGraphToForce(data: InstanceGraphContract) {
  const domainColorMap = new Map(data.domains.map(d => [d.name, d.color]))
  const nodes: ForceNode[] = data.nodes.map(n => {
    const nodeType: ForceNode['type'] = n.type === 'onto' ? 'entity' : n.type === 'asset' ? 'source' : 'entity'
    const color = n.color || domainColorMap.get(n.domain || '') || '#2563EB'
    const health: ForceNode['health'] = n.quality === 'healthy' || (n.health != null && n.health >= 0.8) ? 'good'
      : n.quality === 'gap' || (n.health != null && n.health < 0.8 && n.health > 0) ? 'gap'
      : n.quality === 'missing' ? 'missing' : undefined
    return {
      id: n.id,
      label: n.label,
      type: nodeType,
      color,
      r: n.r || (nodeType === 'source' ? 18 : 26),
      health,
      domain: n.domain,
      s: n.description
    }
  })
  const links: ForceLink[] = data.links.map(l => ({
    s: l.source,
    t: l.target,
    label: l.label || '',
    kind: l.kind === 'relation' ? 'rel' as const
      : l.kind === 'type_instance' ? 'classify' as const
      : l.kind === 'has_asset' ? 'source' as const
      : 'rel' as const
  }))
  return { nodes, links }
}

async function loadBizGraph() {
  bizGraphResult.value = { state: ServiceStateEnum.Loading, data: null, message: '' }
  const res = await getInstanceGraph({ depth: 2 })
  bizGraphResult.value = res
  if (res.state === ServiceStateEnum.Ready && res.data) {
    const mapped = mapInstanceGraphToForce(res.data)
    bizNodes.value = mapped.nodes

    // instance-graph 可能不返回 links，用 relations 接口补齐
    if (mapped.links.length === 0) {
      const relRes = await getBusinessMapRelations({ offset: 0, limit: 200 })
      if (relRes.state === ServiceStateEnum.Ready && relRes.data) {
        const nodeIds = new Set(mapped.nodes.map(n => n.id))
        const labelToId = new Map(res.data.nodes.map(n => [n.label, n.id]))
        const relLinks: ForceLink[] = []
        for (const rel of relRes.data.items) {
          const sId = labelToId.get(rel.source)
          const tId = labelToId.get(rel.target)
          if (sId && tId && nodeIds.has(sId) && nodeIds.has(tId)) {
            relLinks.push({ s: sId, t: tId, label: rel.name, kind: 'rel' })
          }
        }
        bizLinks.value = relLinks
      } else {
        bizLinks.value = mapped.links
      }
    } else {
      bizLinks.value = mapped.links
    }
  }
}

function switchOverviewSub(sub: 'biz' | 'base') {
  overviewSub.value = sub
  if (sub === 'biz' && bizGraphResult.value.state === ServiceStateEnum.Gap) {
    void loadBizGraph()
  }
  nextTick(() => {
    if (sub === 'base' && baseSvgRef.value) baseGraph.init()
    if (sub === 'biz' && bizSvgRef.value) bizGraph.init()
  })
}

// ── 节点点击卡片 ──
interface NodeCardInfo {
  id: string
  label: string
  type: 'entity' | 'source' | 'category'
  domain?: string
  health?: 'good' | 'gap' | 'missing'
  entityType?: string
}
const selectedNodeCard = ref<NodeCardInfo | null>(null)
const nodeCardPos = ref({ x: 0, y: 0 })

function onBizNodeSelect(nodeId: string) {
  const node = bizNodes.value.find(n => n.id === nodeId)
  if (!node) return
  const graphData = bizGraphResult.value.data
  const rawNode = graphData?.nodes.find(n => n.id === nodeId)
  selectedNodeCard.value = {
    id: node.id,
    label: node.label,
    type: node.type,
    domain: node.domain,
    health: node.health,
    entityType: rawNode?.entity_type_key || rawNode?.api_name || (node.type === 'entity' ? node.id : undefined)
  }
  const board = bizBoardRef.value
  if (board) {
    nodeCardPos.value = { x: board.clientWidth / 2 - 100, y: 60 }
  }
}

const bizGraph = useForceGraph(bizSvgRef, bizBoardRef, bizNodes, bizLinks, { marker: 'biz', layered: true, onSelect: onBizNodeSelect })
const baseGraph = useForceGraph(baseSvgRef, baseBoardRef, baseNodes, baseLinks, { marker: 'base' })

// ── 列表页 state ──
const entityKeyword = ref('')
const relationKeyword = ref('')
const logicKeyword = ref('')
const actionKeyword = ref('')
const selectedDomain = ref('all')
const selectedLifecycle = ref('all')
const selectedRelationMode = ref('all')
const selectedLogicGroup = ref<BusinessMapLogicGroup>(BusinessMapLogicGroupEnum.Ability)
const selectedLogicStatus = ref('all')
const selectedLogicStrength = ref('all')
const selectedLogicGap = ref('all')
const selectedLogicId = ref('')
const logicDetailVisible = ref(false)
const logicTestInput = ref('')
const logicTestFocused = ref(false)
const logicTestResult = ref('')
// 试跑走真实 dry-run 接口；三态结果整体保留，不压成一句字符串。
const logicDryRun = ref<LogicDryRunResponseContract | null>(null)
const logicDryRunPending = ref(false)
const selectedActionStatus = ref('all')
const selectedRelationKey = ref('')
const selectedRelation = ref<BusinessMapRelationContract | null>(null)
const relationDetailVisible = ref(false)

const entityPg = usePagination({ mode: 'offset-limit', initialLimit: 10 }) as UsePaginationOffsetReturn
const relationPg = usePagination({ mode: 'offset-limit', initialLimit: 10 }) as UsePaginationOffsetReturn
const logicPg = usePagination({ mode: 'offset-limit', initialLimit: 10 }) as UsePaginationOffsetReturn
const actionPg = usePagination({ mode: 'offset-limit', initialLimit: 10 }) as UsePaginationOffsetReturn

const entitiesResult = ref<ServiceResult<BusinessMapEntityListContract>>({ state: ServiceStateEnum.Gap, data: null, message: '/api/cognitive/business-map/entities 未实现' })
const relationsResult = ref<ServiceResult<BusinessMapRelationListContract>>({ state: ServiceStateEnum.Gap, data: null, message: '/api/cognitive/business-map/relations 未实现' })
const logicsResult = ref<ServiceResult<BusinessMapLogicListContract>>({ state: ServiceStateEnum.Gap, data: null, message: '/api/cognitive/logic 未实现' })
const actionsResult = ref<ServiceResult<BusinessMapActionListContract>>({ state: ServiceStateEnum.Gap, data: null, message: '/api/cognitive/business-map/actions 未实现' })

const entityCount = computed(() => entitiesResult.value.data?.total ?? 0)
const relationCount = computed(() => relationsResult.value.data?.total ?? 0)
const logicCount = computed(() => logicsResult.value.data?.summary.total ?? logicsResult.value.data?.items.length ?? 0)
const logicGapCount = computed(() => logicsResult.value.data?.summary.gap_count ?? 0)
const actionCount = computed(() => actionsResult.value.data?.total ?? 0)

const domainOptions = computed(() => {
  const domains = new Map<string, string>()
  for (const entity of entitiesResult.value.data?.items ?? []) {
    if (entity.domain && getSemanticLabel(entity.domain_label) !== '—') domains.set(entity.domain, entity.domain_label ?? '')
  }
  return [
    { label: '域: 全部', value: 'all' },
    ...Array.from(domains, ([value, label]) => ({ label, value }))
  ]
})
const lifecycleOptions = computed(() => {
  const lifecycles = new Map<string, string>()
  for (const entity of entitiesResult.value.data?.items ?? []) {
    if (entity.lifecycle_state && getSemanticLabel(entity.lifecycle_label) !== '—') lifecycles.set(entity.lifecycle_state, entity.lifecycle_label ?? '')
  }
  return [
    { label: '生命周期: 全部', value: 'all' },
    ...Array.from(lifecycles, ([value, label]) => ({ label, value }))
  ]
})
const relationModeOptions = [{ label: '发现模式：全部', value: 'all' }, { label: '显式声明', value: 'declared' }, { label: '推断发现', value: 'learned' }]
const logicGroupOptions = [
  { label: '分组: 按业务能力', value: BusinessMapLogicGroupEnum.Ability },
  { label: '分组: 按业务场景', value: BusinessMapLogicGroupEnum.Scenario },
  { label: '分组: 按治理状态', value: BusinessMapLogicGroupEnum.Status },
  { label: '分组: 按逻辑类型', value: BusinessMapLogicGroupEnum.Type },
  { label: '不分组', value: BusinessMapLogicGroupEnum.None }
]
const logicStatusOptions = computed(() => buildLogicOptions('状态', 'status', 'status_label'))
const logicStrengthOptions = computed(() => buildLogicOptions('强度', 'strength', 'strength_label'))
const logicGapOptions = [
  { label: '治理缺口: 不限', value: 'all' },
  { label: '仅看有缺口', value: 'gap' },
  { label: '仅看已收紧', value: 'clean' }
]
const actionStatusOptions = [{ label: '状态: 全部', value: 'all' }, { label: '已绑定', value: 'bound' }, { label: '未实现', value: 'missing' }]

const displayedEntities = computed(() => entitiesResult.value.data?.items ?? [])
const displayedLogics = computed(() => logicsResult.value.data?.items ?? [])

const groupedLogics = computed(() => {
  if (selectedLogicGroup.value === BusinessMapLogicGroupEnum.None) return [{ label: '', items: displayedLogics.value }]
  const groups = new Map<string, BusinessMapLogicContract[]>()
  for (const logic of displayedLogics.value) {
    const label = getLogicGroupLabel(logic)
    groups.set(label, [...(groups.get(label) ?? []), logic])
  }
  return Array.from(groups, ([label, items]) => ({ label, items }))
})

const selectedLogic = computed(() => displayedLogics.value.find((logic) => logic.id === selectedLogicId.value) ?? null)

const lifecycleSummary = computed(() => {
  const entities = entitiesResult.value.data?.items ?? []
  const summaries = new Map<string, { label: string; count: number }>()
  for (const entity of entities) {
    if (!(entity.lifecycle_state && getSemanticLabel(entity.lifecycle_label) !== '—')) continue
    const current = summaries.get(entity.lifecycle_state) ?? { label: entity.lifecycle_label ?? '', count: 0 }
    current.count += 1
    summaries.set(entity.lifecycle_state, current)
  }
  return Array.from(summaries, ([state, summary]) => ({ state: summary.label, count: summary.count, copy: state }))
})

function getSemanticLabel(value?: string | null) {
  return value && /\p{Script=Han}/u.test(value) ? value : '—'
}

function getRelationLabelGap(value: string | null | undefined, gap: string) {
  return value && /\p{Script=Han}/u.test(value) ? value : gap
}

function getEntitySources(entity: { source_labels?: string[]; source_summaries?: string[]; source_summary?: string }) {
  const rawSources = entity.source_labels?.length ? entity.source_labels : entity.source_summaries?.length ? entity.source_summaries : entity.source_summary ? [entity.source_summary] : []
  return Array.from(new Set(rawSources.filter((source) => /\p{Script=Han}/u.test(source))))
}

function buildLogicOptions(title: string, valueKey: 'status' | 'strength', labelKey: 'status_label' | 'strength_label') {
  const values = new Map<string, string>()
  for (const logic of logicsResult.value.data?.items ?? []) {
    if (logic[valueKey] && getSemanticLabel(logic[labelKey]) !== '—') values.set(logic[valueKey], logic[labelKey] ?? '')
  }
  return [{ label: `${title}: 全部`, value: 'all' }, ...Array.from(values, ([value, label]) => ({ label, value }))]
}

function getLogicGroupLabel(logic: BusinessMapLogicContract) {
  if (selectedLogicGroup.value === BusinessMapLogicGroupEnum.Scenario) return logic.scenario || '缺少业务场景'
  if (selectedLogicGroup.value === BusinessMapLogicGroupEnum.Status) return getSemanticLabel(logic.status_label)
  if (selectedLogicGroup.value === BusinessMapLogicGroupEnum.Type) return getSemanticLabel(logic.logic_type_label)
  return logic.ability_ref?.label || '未归属能力'
}

function getLogicAppliesToText(logic: BusinessMapLogicContract) {
  return logic.applies_to.length ? logic.applies_to.map((item) => item.label).join('、') : '未绑定对象'
}

function selectLogic(logicId: string) {
  selectedLogicId.value = logicId
  const logic = logicsResult.value.data?.items.find((item) => item.id === logicId)
  logicTestInput.value = logic?.sample_input ?? ''
  logicTestResult.value = ''
  logicDryRun.value = null
  logicDetailVisible.value = true
}

const dryStatusText: Record<string, string> = { matched: '命中', unmatched: '未命中', review: '转人工' }
function dryStatusLabel(status: string): string {
  return dryStatusText[status] ?? status
}

async function runLogicPreview() {
  if (!selectedLogic.value) return
  logicDryRunPending.value = true
  logicTestResult.value = ''
  logicDryRun.value = null
  const result = await runLogicDryRun(selectedLogic.value.id, { input: logicTestInput.value, context: {} })
  logicDryRunPending.value = false
  if (result.state === ServiceStateEnum.Ready && result.data) {
    logicDryRun.value = result.data
    return
  }
  // 试跑失败不能显示成"未命中" —— 那是把不可裁定当成了结论。
  logicTestResult.value = `试跑未完成：${result.message ?? '后端未返回结果'}`
}

async function loadEntities() {
  entitiesResult.value = await getBusinessMapEntities({ keyword: entityKeyword.value, domain: selectedDomain.value, lifecycle: selectedLifecycle.value, offset: entityPg.offset.value, limit: entityPg.limit.value })
  entityPg.setTotal(entitiesResult.value.data?.total ?? 0)
}
async function loadRelations() {
  relationsResult.value = await getBusinessMapRelations({ keyword: relationKeyword.value, mode: selectedRelationMode.value, offset: relationPg.offset.value, limit: relationPg.limit.value })
  relationPg.setTotal(relationsResult.value.data?.total ?? 0)
}
async function loadLogics() {
  logicsResult.value = await getBusinessMapLogics({ keyword: logicKeyword.value, status: selectedLogicStatus.value, strength: selectedLogicStrength.value, gap: selectedLogicGap.value, offset: logicPg.offset.value, limit: logicPg.limit.value })
  logicPg.setTotal(logicsResult.value.data?.summary.total ?? 0)
}
async function loadActions() {
  actionsResult.value = await getBusinessMapActions({ keyword: actionKeyword.value, status: selectedActionStatus.value, offset: actionPg.offset.value, limit: actionPg.limit.value })
  actionPg.setTotal(actionsResult.value.data?.total ?? 0)
}

function openEntity(entityType: string) {
  router.push({ name: 'CognitiveObjectExplorer', query: { type: entityType } })
}

function editEntity(entityType: string) {
  router.push({ name: 'CognitiveEntityWorkbench', params: { entityType } })
}

// ── 分类 tab state ──
const selectedCatId = ref('')
const catTreeResult = ref<ServiceResult<CategoryTreeContract>>({ state: ServiceStateEnum.Gap, data: null, message: 'GET /api/cognitive/categories 未实现' })
const catDetailResult = ref<ServiceResult<CategoryDetailContract>>({ state: ServiceStateEnum.Gap, data: null, message: '请选择分类节点' })

async function loadCategoryTree() {
  catTreeResult.value = { state: ServiceStateEnum.Loading, data: null, message: '' }
  catTreeResult.value = await getCategoryTree()
}

async function loadCategoryDetail() {
  if (!selectedCatId.value) return
  catDetailResult.value = { state: ServiceStateEnum.Loading, data: null, message: '' }
  catDetailResult.value = await getCategoryDetail(selectedCatId.value)
}

function selectCategory(catId: string) {
  selectedCatId.value = catId
  void loadCategoryDetail()
}

function getRelationKey(relation: BusinessMapRelationContract) {
  return `${relation.source}-${relation.name}-${relation.target}`
}

function selectRelation(relation: BusinessMapRelationContract) {
  selectedRelation.value = relation
  selectedRelationKey.value = getRelationKey(relation)
  relationDetailVisible.value = true
}

watch([entityKeyword, selectedDomain, selectedLifecycle], () => { entityPg.setPage(1); void loadEntities() })
watch(() => route.query.page, (page) => {
  activePage.value = definitionPages.includes(page as BusinessMapPage) ? page as BusinessMapPage : 'overview'
})
watch([relationKeyword, selectedRelationMode], () => { relationPg.setPage(1); void loadRelations() })
watch([logicKeyword, selectedLogicStatus, selectedLogicStrength, selectedLogicGap], () => { logicPg.setPage(1); void loadLogics() })
watch([() => entityPg.offset.value, () => entityPg.limit.value], () => { void loadEntities() })
watch([() => relationPg.offset.value, () => relationPg.limit.value], () => { void loadRelations() })
watch([() => logicPg.offset.value, () => logicPg.limit.value], () => { void loadLogics() })
watch([() => actionPg.offset.value, () => actionPg.limit.value], () => { void loadActions() })
watch(selectedLogic, (logic) => {
  if (!logic) {
    logicTestInput.value = ''
    logicTestResult.value = ''
    logicDryRun.value = null
  }
})
watch([actionKeyword, selectedActionStatus], () => { actionPg.setPage(1); void loadActions() })

void loadEntities()
void loadRelations()
void loadLogics()
void loadActions()
void loadBizGraph()
</script>
<style lang="scss" scoped>
.business-map-page {
  display: flex;
  flex-direction: column;
  height: 100vh;
  overflow: hidden;
  color: var(--ink);
}

.business-map-main {
  flex: 1 1 auto;
  min-height: 0;
  min-width: 0;
  padding: var(--spacing-12) var(--spacing-24) var(--spacing-48);
  overflow-y: auto;
}

// ── 总览 ──
.overview-subpage {
  padding-top: var(--spacing-8);
}

.ov-page-title {
  font-family: system-ui, sans-serif;
  font-size: var(--fs-page-title, 16px);
  font-weight: var(--fw-bold, 700);
  line-height: 1.25;
  margin-bottom: 6px;
  color: var(--ink);
}

.ov-page-sub {
  font-size: 12px;
  color: var(--muted);
  line-height: 1.7;
  max-width: 760px;
  margin-bottom: 20px;
}

.sub-tabs {
  display: flex;
  gap: 0;
  border-bottom: 1px solid var(--line);
  margin-bottom: 20px;
}

.sub-tab {
  padding: 8px 16px;
  font-size: 13px;
  font-weight: 700;
  color: var(--faint);
  cursor: pointer;
  border: 0;
  background: none;
  border-bottom: 2px solid transparent;
  margin-bottom: -1px;
  font-family: inherit;
  transition: 0.12s;

  &:hover { color: var(--ink); }
  &.active { color: var(--graph); border-bottom-color: var(--graph); }
}

.definition-toolbar {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 7px;
  min-height: 42px;
  margin: -5px 0 14px;
  padding: 6px 8px;
  border: 1px solid #E5E7EB;
  border-radius: 9px;
  background: #FFFFFF;
}

.definition-toolbar-label {
  padding: 0 7px 0 4px;
  color: var(--faint);
  font-size: 11px;
  font-weight: 800;
}

.definition-toolbar a {
  display: inline-flex;
  align-items: center;
  min-height: 28px;
  padding: 0 10px;
  border: 1px solid transparent;
  border-radius: 6px;
  color: var(--muted);
  font-size: 11px;
  font-weight: 700;
  text-decoration: none;
  transition: background 0.12s, border-color 0.12s, color 0.12s;
}

.definition-toolbar a:hover,
.definition-toolbar a.router-link-active {
  border-color: #E5E7EB;
  background: #f6efe8;
  color: var(--graph);
}

.definition-toolbar a.definition-toolbar-home,
.definition-toolbar a.definition-toolbar-journey {
  border-color: #E5E7EB;
  background: #f6efe8;
  color: var(--graph);
}

.definition-toolbar-spacer { flex: 1 1 auto; }

.definition-toolbar a.definition-toolbar-secondary {
  border-color: #E5E7EB;
  color: var(--graph);
}

.definition-toolbar a.definition-toolbar-primary {
  border-color: var(--graph);
  background: var(--graph);
  color: #fff;
  padding-inline: 12px;
}

.definition-toolbar a.definition-toolbar-primary:hover {
  border-color: #965f38;
  background: #965f38;
  color: #fff;
}

.fg-graph-sec {
  border: 1px solid var(--line);
  border-radius: 12px;
  background: var(--panel);
  padding: 16px;
}

.fg-graph-head {
  display: flex;
  justify-content: space-between;
  align-items: baseline;
  gap: 12px;
  margin-bottom: 10px;
  flex-wrap: wrap;

  h2 { font-family: system-ui, sans-serif; font-size: 16px; color: var(--ink); }
  p { font-size: 11px; color: var(--muted); line-height: 1.6; }
}

.fg-board {
  position: relative;
  width: 100%;
  height: 720px;
  background: radial-gradient(circle at 50% 40%, rgba(181, 122, 78, 0.05), transparent 60%), var(--deep, #F3F4F6);
  border-radius: 10px;
  overflow: hidden;
}

.fg-svg {
  width: 100%;
  height: 100%;
  display: block;
  touch-action: none;
}

.fg-hint {
  position: absolute;
  right: 14px;
  top: 10px;
  z-index: 8;
  color: var(--faint);
  font-size: 10px;
  pointer-events: none;
  letter-spacing: 0.02em;
}

.fg-legend {
  display: flex;
  flex-wrap: wrap;
  gap: 14px;
  margin-top: 10px;
  font-size: 11px;
  color: var(--muted);
}

.fg-lg {
  display: inline-flex;
  align-items: center;
  gap: 5px;
}

.fg-lg-line {
  width: 18px;
  height: 2px;
  border-radius: 2px;
}

.fg-lg-box {
  width: 11px;
  height: 11px;
  border-radius: 3px;
}

.semantic-entry-strip {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 8px 14px;
  margin-top: 14px;
  padding: 11px 13px;
  border: 1px solid #E5E7EB;
  border-radius: 8px;
  background: #FFFFFF;
  font-size: 11px;
}

.semantic-entry-label { color: var(--faint); font-weight: 800; }
.semantic-entry-strip a { display: inline-flex; align-items: center; gap: 5px; color: var(--graph); font-weight: 800; text-decoration: none; }
.semantic-entry-strip a:hover { text-decoration: underline; }
.semantic-dot { width: 7px; height: 7px; border-radius: 50%; }
.semantic-dot.journey { background: #16A34A; }
.semantic-dot.rule { background: #D97706; }
.semantic-dot.evidence { background: #8b7fd1; }
.semantic-dot.asset { background: #2563EB; }

// Force graph node/link interaction styles (global within this scope via deep SVG)
:deep(.fg-gnode) { cursor: grab; }
:deep(.fg-gnode.dragging) { cursor: grabbing; }
:deep(.fg-gnode), :deep(.fg-glink), :deep(.fg-glabel-edge) { transition: opacity 0.22s ease; }
:deep(.fg-gnode.dim) { opacity: 0.08; }
:deep(.fg-glink.dim) { opacity: 0.04; }
:deep(.fg-glabel-edge.dim) { opacity: 0.04; }
:deep(.fg-glink.lit) { stroke: var(--graph) !important; stroke-width: 2.7 !important; }
:deep(.fg-core) { transition: transform 0.2s cubic-bezier(0.34, 1.56, 0.64, 1); transform-box: fill-box; transform-origin: center; }
:deep(.fg-gnode.pop .fg-core) { transform: scale(1.32); }
:deep(.fg-gnode .fg-label) { fill: var(--ink); paint-order: stroke; stroke: #F3F4F6; stroke-width: 4px; stroke-linejoin: round; }

// ── 子页通用 ──
.subpage-head {
  position: sticky;
  top: 0;
  z-index: var(--z-sticky);
  padding: var(--spacing-4) 0 var(--spacing-8);
  margin: calc(-1 * var(--spacing-12)) 0 var(--spacing-8);
  background: var(--paper-2);
}

.page-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--spacing-16);
  margin-bottom: var(--spacing-6);
}
.page-actions { display: flex; align-items: center; gap: var(--spacing-6); margin-left: auto; }

.page-title {
  display: flex;
  align-items: center;
  gap: var(--spacing-6);
  margin: 0 0 var(--spacing-2);
  color: var(--ink);
  font-size: var(--font-size-16);
  font-weight: var(--font-weight-bold);
}

.title-count {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 30px;
  padding: var(--spacing-3) var(--spacing-8);
  border: 1px solid var(--line);
  border-radius: var(--radius-full);
  background: var(--panel);
  color: var(--graph);
  font-family: 'SF Mono', Menlo, monospace;
  font-size: var(--font-size-12);
  font-weight: var(--font-weight-bold);
  letter-spacing: 0;
}

.page-subtitle {
  max-width: 760px;
  margin: 0;
  color: var(--muted);
  font-size: var(--font-size-11);
  line-height: 1.5;
}

.state-strip {
  display: inline-flex;
  align-items: center;
  gap: var(--spacing-4);
  margin-left: var(--spacing-16);
}

.state-chip {
  display: inline-flex;
  align-items: center;
  gap: var(--spacing-2);
  padding: var(--spacing-1) var(--spacing-8);
  border: 1px solid var(--line);
  border-radius: var(--radius-full);
  color: var(--muted);
  font-size: var(--font-size-10);
  font-weight: var(--font-weight-regular);

  &.experimental {
    border-color: color-mix(in srgb, var(--gap), transparent 60%);
    background: color-mix(in srgb, var(--gap), transparent 88%);
    color: var(--gap);
  }

  &.active {
    border-color: color-mix(in srgb, var(--good), transparent 60%);
    background: color-mix(in srgb, var(--good), transparent 88%);
    color: var(--good);
  }

  &.deprecated {
    border-color: var(--line);
    background: var(--panel);
    color: var(--faint);
  }
}

.filter-row { display: flex; flex-wrap: wrap; align-items: center; gap: var(--spacing-6); margin-bottom: var(--spacing-8); }
.readonly-badge { display: inline-flex; align-items: center; padding: 7px 12px; border: 1px solid var(--line); border-radius: 99px; background: var(--panel); color: var(--muted); font-size: 12px; font-weight: 800; white-space: nowrap; }
.filter-search { max-width: 200px; min-width: 140px; }
.filter-select { width: 120px; }
.filter-select.wide { width: 150px; }
.filter-action { margin-left: auto; }

.index-table { width: 100%; border-collapse: collapse; border-radius: 14px; background: var(--panel); font-size: 13px; overflow: hidden; }
.index-table th { padding: 10px 12px; border-bottom: 1px solid var(--line-soft); background: var(--line-soft); color: var(--muted); font-size: 11px; font-weight: 600; letter-spacing: 0.04em; text-align: left; text-transform: uppercase; }
.index-table td { padding: 12px; border-bottom: 1px solid var(--line-soft); vertical-align: top; }
.index-table tbody tr { cursor: pointer; transition: background 0.1s; &:hover { background: var(--line-soft); } }
.object-table { min-width: 920px; }
.object-actions { min-width: 140px; white-space: nowrap; }.object-action { padding: 5px 7px; border: 1px solid var(--color-border-default); border-radius: var(--radius-sm); background: var(--color-bg-container); color: var(--muted); font-size: var(--font-size-10); font-weight: var(--font-weight-bold); cursor: pointer; }.object-action+.object-action { margin-left: 4px; }.object-action.primary { border-color: #b8d1da; background: #eef7f9; color: #176b87; }.object-action:hover { border-color: #9eabb3; }
.table-name { color: var(--ink); font-weight: 700; }
.table-alias { margin-left: 6px; color: var(--muted); font-size: 11px; }
.table-desc { margin-top: 4px; color: var(--muted); font-size: 12px; line-height: 1.5; }
.table-status { font-size: 11px; font-weight: 600; }
.table-status.good { color: var(--good); }
.table-status.warn { color: var(--gap); }
.table-status.bad { color: var(--danger); }
.table-muted { color: var(--muted); }
.table-tag { display: inline-flex; align-items: center; padding: 3px 8px; border-radius: 99px; font-size: 10px; font-weight: 700; }
.table-tag.declared, .table-tag.deterministic { background: var(--line-soft); color: var(--muted); }
.table-tag.learned, .table-tag.exp { background: color-mix(in srgb, var(--gap), transparent 88%); color: var(--gap); }
.table-tag.reasoning, .table-tag.expert, .table-tag.active { background: color-mix(in srgb, var(--good), transparent 88%); color: var(--good); }
.table-tag.dep { background: var(--line-soft); color: var(--muted); }
.cap-list, .source-list { display: flex; flex-wrap: wrap; gap: 6px; }
.source-chip { display: inline-flex; align-items: center; padding: 3px 8px; border-radius: 99px; background: var(--line-soft); color: var(--source); font-size: 10px; font-weight: 700; }
.schema-table { width: 100%; border-collapse: collapse; font-size: 12px; }
.schema-table th { padding: 8px 10px; border-bottom: 1px solid var(--line-soft); background: var(--line-soft); color: var(--muted); font-size: 10px; text-align: left; }
.schema-table td { padding: 9px 10px; border-bottom: 1px solid var(--line-soft); color: var(--muted); vertical-align: top; }
.note { margin-top: 14px; padding: 12px 14px; border-radius: 14px; background: var(--panel); color: var(--muted); font-size: 12px; line-height: 1.7; }
.note b { color: var(--ink); }
.relation-index-table tbody tr { cursor: pointer; }
.relation-index-table tbody tr.selected { background: var(--line-soft); }
.relation-arrow { margin: 0 8px; color: var(--muted); }

.rel-list-col {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.rel-detail {
  padding: 4px 0;
}
.detail-top { display: flex; align-items: flex-start; justify-content: space-between; gap: 18px; margin-bottom: 14px; }
.detail-kicker { margin-bottom: 5px; color: var(--muted); font-size: 10px; font-weight: 900; letter-spacing: 0.08em; text-transform: uppercase; }
.detail-top h2 { margin: 0 0 6px; color: var(--ink); font-family: system-ui, sans-serif; font-size: 22px; letter-spacing: -0.03em; }
.detail-top p { max-width: 680px; margin: 0; color: var(--muted); font-size: 12px; line-height: 1.7; }
.rel-graph { display: grid; grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr); align-items: center; gap: 12px; padding: 16px; border: 1px solid var(--line); border-radius: 16px; background: var(--line-soft); }
.rel-node { padding: 12px 14px; border: 1px solid var(--line); border-radius: 14px; background: var(--panel); color: var(--ink); font-size: 13px; font-weight: 900; text-align: center; }
.rel-edge { position: relative; min-width: 170px; padding: 7px 16px; border-top: 1px solid var(--line); border-bottom: 1px solid var(--line-soft); color: var(--muted); font-family: 'SF Mono', Menlo, monospace; font-size: 11px; font-weight: 800; text-align: center; }
.rel-meta-grid { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 10px; margin-top: 12px; }
.rel-meta-card { padding: 11px 12px; border: 1px solid var(--line-soft); border-radius: 13px; background: var(--panel); }
.rel-meta-card span, .rel-build-grid span { display: block; margin-bottom: 6px; color: var(--muted); font-size: 10px; font-weight: 800; }
.rel-meta-card strong { color: var(--ink); font-size: 12px; line-height: 1.45; }
.rel-section { padding-top: 14px; margin-top: 14px; border-top: 1px solid var(--line-soft); }
.rel-section-head { display: flex; align-items: baseline; justify-content: space-between; gap: 12px; margin-bottom: 10px; }
.rel-section-head h3 { margin: 0; color: var(--ink); font-size: 13px; font-weight: 900; }
.rel-section-head span { color: var(--muted); font-size: 10px; font-weight: 800; letter-spacing: 0.04em; text-transform: uppercase; }
.rel-build-grid { display: grid; grid-template-columns: repeat(4, minmax(0, 1fr)); gap: 10px; }
.rel-build-grid article { padding: 11px 12px; border: 1px dashed color-mix(in srgb, var(--gap), transparent 60%); border-radius: 13px; background: color-mix(in srgb, var(--gap), transparent 90%); }
.rel-build-grid p { margin: 0; color: var(--muted); font-size: 12px; line-height: 1.55; }
.relation-schema-table { border: 1px solid var(--line-soft); border-radius: 12px; overflow: hidden; }
.rel-empty-panel { padding: 16px; border: 1px dashed var(--line); border-radius: 14px; background: var(--line-soft); color: var(--muted); font-size: 12px; line-height: 1.7; }
.empty-hint { padding: 24px; color: var(--muted); text-align: center; }
.logic-subpage { min-width: 0; }
.logic-toolbar { padding: var(--spacing-12); border: 1px solid var(--line); border-radius: var(--radius-lg); background: var(--panel); }
.logic-search { max-width: 360px; }
.logic-list-panel { border: 1px solid var(--line); border-radius: var(--radius-xl); background: var(--panel); box-shadow: var(--shadow-sm); overflow: hidden; }
.logic-list-head, .logic-row { display: grid; grid-template-columns: minmax(0, 1.2fr) 96px 96px 96px; gap: var(--spacing-8); align-items: center; }
.logic-list-head { padding: var(--spacing-10) var(--spacing-14); border-bottom: 1px solid var(--line-soft); background: var(--line-soft); color: var(--muted); font-size: var(--font-size-10); font-weight: var(--font-weight-bold); letter-spacing: 0.08em; text-transform: uppercase; }
.logic-group-row { padding: var(--spacing-10) var(--spacing-14); border-bottom: 1px solid var(--line-soft); background: var(--line-soft); color: var(--ink); font-size: var(--font-size-11); font-weight: var(--font-weight-bold); letter-spacing: 0.04em; }
.logic-row { padding: var(--spacing-12) var(--spacing-14); border-bottom: 1px solid var(--line-soft); cursor: pointer; transition: background 0.1s; }
.logic-row:hover, .logic-row.selected { background: var(--line-soft); }
.logic-name { margin-bottom: var(--spacing-4); color: var(--ink); font-size: var(--font-size-13); font-weight: var(--font-weight-bold); }
.logic-intent { margin: 0; color: var(--muted); font-size: var(--font-size-11); line-height: 1.5; }
.logic-cell { color: var(--muted); font-size: var(--font-size-12); }
.logic-pill, .logic-chip { display: inline-flex; align-items: center; justify-content: center; width: fit-content; border-radius: var(--radius-full); background: var(--line-soft); color: var(--ink); font-size: var(--font-size-10); font-weight: var(--font-weight-bold); }
.logic-pill { padding: var(--spacing-4) var(--spacing-8); }
.logic-chip { padding: var(--spacing-5) var(--spacing-8); }
.logic-preview-head { display: flex; justify-content: flex-start; gap: var(--spacing-14); padding: var(--spacing-12) var(--spacing-18) 0; }
.logic-meta-row, .logic-action-row, .logic-chip-row { display: flex; flex-wrap: wrap; gap: var(--spacing-6); }
.logic-preview-body { padding: var(--spacing-14) var(--spacing-18); }
.logic-block { padding: var(--spacing-12) var(--spacing-14); margin-bottom: var(--spacing-8); border: 1px solid var(--line); border-radius: var(--radius-lg); background: var(--paper); }
.logic-block-title { margin-bottom: var(--spacing-6); color: var(--muted); font-size: var(--font-size-10); font-weight: var(--font-weight-bold); letter-spacing: 0.08em; text-transform: uppercase; }
.logic-block-copy { margin: 0; color: var(--muted); font-size: var(--font-size-12); line-height: 1.6; }
.logic-kv-grid { display: grid; grid-template-columns: 86px minmax(0, 1fr); gap: var(--spacing-7) var(--spacing-10); color: var(--muted); font-size: var(--font-size-11); }
.logic-kv-grid b { color: var(--ink); line-height: 1.45; }
.logic-read-write-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--spacing-8); }
.logic-code-list { display: grid; gap: var(--spacing-5); }
.logic-code-list code { width: fit-content; padding: var(--spacing-3) var(--spacing-6); border-radius: var(--radius-sm); background: var(--line-soft); color: var(--graph); font-family: 'SF Mono', Menlo, monospace; font-size: var(--font-size-11); }
.logic-test-panel { padding: var(--spacing-16) var(--spacing-20); border-top: 1px solid var(--line-soft); background: var(--paper-2); }
.logic-test-actions { align-items: center; margin-top: var(--spacing-8); }
.logic-test-actions :deep(.n-button) { min-height: var(--spacing-28); }
.logic-result-grid { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: var(--spacing-8); margin-top: var(--spacing-10); }
.logic-result-grid div { padding: var(--spacing-10); border: 1px solid var(--line); border-radius: var(--radius-lg); background: var(--paper); }
.logic-result-grid b { display: block; margin-bottom: var(--spacing-4); color: var(--good); font-size: var(--font-size-11); }
.logic-result-grid p { margin: 0; color: var(--muted); font-size: var(--font-size-11); line-height: 1.55; }

/* 负向下界 —— 与正向声明视觉分离：禁止推理用 danger，转人工用 gap */
.logic-block-negative { border-color: color-mix(in srgb, var(--danger), transparent 65%); background: color-mix(in srgb, var(--danger), transparent 93%); }
.logic-block-title.negative { color: var(--danger); }
.logic-neg-list, .logic-review-list { margin: 0; padding-left: var(--spacing-16); display: grid; gap: var(--spacing-5); }
.logic-neg-list li { color: var(--danger); font-size: var(--font-size-11); line-height: 1.6; }
.logic-review-list li { color: var(--gap); font-size: var(--font-size-11); line-height: 1.6; }
.logic-neg-empty { margin: 0; color: var(--danger); font-size: var(--font-size-11); line-height: 1.6; }
.logic-cue-note { margin: var(--spacing-6) 0 0; color: var(--faint); font-size: var(--font-size-10); line-height: 1.55; }
.logic-chip.warn { background: color-mix(in srgb, var(--gap), transparent 85%); color: var(--gap); }
.logic-gap-badge { margin-left: var(--spacing-6); padding: var(--spacing-2) var(--spacing-5); border-radius: var(--radius-sm); background: color-mix(in srgb, var(--danger), transparent 88%); color: var(--danger); font-size: var(--font-size-10); font-weight: var(--font-weight-bold); cursor: help; }
.title-gap-count { margin-left: var(--spacing-8); padding: var(--spacing-2) var(--spacing-8); border-radius: var(--radius-full); background: color-mix(in srgb, var(--danger), transparent 88%); color: var(--danger); font-size: var(--font-size-11); font-weight: var(--font-weight-bold); }
.logic-gap-banner { display: flex; flex-wrap: wrap; gap: var(--spacing-6); align-items: center; margin-top: var(--spacing-8); padding: var(--spacing-8) var(--spacing-10); border-radius: var(--radius-lg); background: color-mix(in srgb, var(--danger), transparent 91%); color: var(--danger); font-size: var(--font-size-10); line-height: 1.55; }

/* 三态试跑结果 */
.logic-dry-result { margin-top: var(--spacing-10); }
.logic-dry-head { display: flex; flex-wrap: wrap; gap: var(--spacing-8); align-items: center; }
.logic-dry-meta { color: var(--faint); font-size: var(--font-size-10); font-family: var(--font-family-mono, monospace); }
.logic-status-pill { padding: var(--spacing-3) var(--spacing-8); border-radius: var(--radius-full); font-size: var(--font-size-10); font-weight: var(--font-weight-bold); }
.logic-status-pill.matched { background: color-mix(in srgb, var(--good), transparent 86%); color: var(--good); }
.logic-status-pill.unmatched { background: var(--line-soft); color: var(--muted); }
.logic-status-pill.review { background: color-mix(in srgb, var(--gap), transparent 85%); color: var(--gap); }
.logic-review-note { margin: var(--spacing-8) 0 0; padding: var(--spacing-8) var(--spacing-10); border-radius: var(--radius-lg); background: color-mix(in srgb, var(--gap), transparent 88%); color: var(--gap); font-size: var(--font-size-11); line-height: 1.6; }

@media (max-width: 1100px) {
  .index-table { min-width: 860px; }
  .business-map-main { overflow-x: auto; }
  .cat-layout { grid-template-columns: 1fr; }
}

// ── 分类 tab ──
.cat-layout {
  display: grid;
  grid-template-columns: 240px minmax(0, 1fr);
  gap: 14px;
  align-items: start;
}

.cat-panel {
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: 12px;
  overflow: hidden;
}

.cat-panel-head {
  padding: 10px 13px;
  border-bottom: 1px solid var(--line);
  background: var(--line-soft);
  font-size: 12px;
  font-weight: 900;
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.cat-panel-body {
  padding: 8px;
  max-height: 600px;
  overflow-y: auto;
}

.cat-node {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 10px;
  border-radius: 9px;
  font-size: 12px;
  color: var(--muted);
  cursor: pointer;
  transition: 0.1s;

  &:hover, &.active { background: rgba(181, 122, 78, 0.08); color: var(--ink); }
  &.child { padding-left: 24px; }
}

.cat-cnt {
  margin-left: auto;
  font-size: 11px;
  color: var(--muted);
  font-family: 'SF Mono', Menlo, monospace;
}

.cat-detail {
  padding: 18px 20px;
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: 12px;
  min-height: 200px;
}

.cd-head {
  display: flex;
  align-items: center;
  gap: 10px;
  flex-wrap: wrap;
  margin-bottom: 4px;
}

.cd-name {
  font-family: system-ui, sans-serif;
  font-size: 22px;
  font-weight: 800;
  color: var(--ink);
}

.cd-path {
  font-size: 10px;
  color: var(--faint);
  font-family: 'SF Mono', Menlo, monospace;
}

.cd-id {
  font-size: 10px;
  color: var(--faint);
  font-family: 'SF Mono', Menlo, monospace;
  margin-bottom: 16px;
}

.cd-supply-chip {
  display: inline-flex;
  align-items: center;
  padding: 2px 8px;
  border-radius: 99px;
  background: rgba(181, 122, 78, 0.1);
  color: var(--good);
  font-size: 10px;
  font-weight: 700;
}

.cd-exclusive {
  font-size: 11px;
  color: var(--muted);
  font-weight: 700;
}

.cd-sec {
  margin-top: 18px;
}

.cd-sec-head {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 10px;
  padding-bottom: 7px;
  border-bottom: 1px solid var(--line);
}

.cd-sec-title {
  font-size: 13px;
  font-weight: 800;
  color: var(--ink);
}

.cd-sec-tag {
  font-size: 10px;
  font-weight: 800;
  padding: 2px 8px;
  border-radius: 99px;
}

.cd-sec.attr .cd-sec-tag { background: rgba(181, 122, 78, 0.14); color: var(--graph); }
.cd-sec.rel .cd-sec-tag { background: rgba(181, 122, 78, 0.14); color: var(--graph); }
.cd-sec.logic .cd-sec-tag { background: rgba(168, 155, 140, 0.14); color: #9CA3AF; }
.cd-sec.action .cd-sec-tag { background: rgba(181, 122, 78, 0.14); color: var(--good); }

.cd-sec-count {
  font-size: 11px;
  color: var(--faint);
  margin-left: auto;
}

.cd-def {
  font-size: 13px;
  color: var(--ink);
  line-height: 1.7;
  padding: 11px 13px;
  background: var(--line-soft);
  border: 1px solid var(--line);
  border-radius: 10px;
  margin-bottom: 10px;
}

.cd-kv {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(160px, 1fr));
  gap: 8px;
}

.cd-kv-item {
  background: var(--line-soft);
  border: 1px solid var(--line);
  border-radius: 9px;
  padding: 9px 11px;
}

.cd-kv-label {
  font-size: 10px;
  font-weight: 800;
  color: var(--faint);
  text-transform: uppercase;
  letter-spacing: 0.04em;
  margin-bottom: 4px;
}

.cd-kv-value {
  font-size: 12px;
  color: var(--ink);
  line-height: 1.5;
}

.cd-chips {
  display: flex;
  gap: 5px;
  flex-wrap: wrap;
}

.chip {
  display: inline-flex;
  align-items: center;
  border-radius: 999px;
  padding: 3px 9px;
  font-size: 11px;
  font-weight: 700;
  background: rgba(181, 122, 78, 0.12);
  color: var(--graph);

  &.alias { background: rgba(127, 140, 141, 0.14); color: var(--muted); }
}

.cd-empty-inline {
  font-size: 11px;
  color: var(--faint);
}

.cd-empty-box {
  padding: 18px;
  text-align: center;
  font-size: 12px;
  color: var(--faint);
  border: 1px dashed var(--line);
  border-radius: 9px;
}

.cd-rel {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 9px 12px;
  border: 1px solid var(--line);
  border-radius: 9px;
  background: var(--line-soft);
  margin-bottom: 6px;
  font-size: 12px;
}

.cd-rel-src { font-weight: 700; color: var(--graph); }
.cd-rel-arrow { color: var(--faint); font-family: 'SF Mono', Menlo, monospace; font-size: 11px; }
.cd-rel-tgt { font-weight: 700; color: var(--ink); }
.cd-rel-desc { color: var(--muted); font-size: 11px; margin-left: auto; }

.cd-logic-intent {
  font-size: 12px;
  color: var(--ink);
  line-height: 1.7;
  padding: 10px 12px;
  background: rgba(168, 155, 140, 0.06);
  border: 1px solid rgba(168, 155, 140, 0.2);
  border-radius: 9px;
  margin-bottom: 10px;
}

.cd-kw {
  font-size: 11px;
  color: var(--muted);
  line-height: 1.8;
  padding: 9px 12px;
  background: var(--line-soft);
  border: 1px solid var(--line);
  border-radius: 9px;

  b { color: var(--ink); font-weight: 700; }
}

.cd-kw-hit { color: var(--graph); }
.cd-kw-exc { color: var(--danger); }
.cd-kw-doc { color: var(--gap); }

.cd-classify-status {
  margin-top: 10px;

  .cd-kv-label { margin-bottom: 6px; }
  .cd-chips { margin-bottom: 8px; }
}

.cd-pending-row {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 5px 8px;
  border-radius: 6px;
  background: rgba(224, 148, 75, 0.06);
  border: 1px solid rgba(224, 148, 75, 0.15);
  margin-bottom: 4px;
  font-size: 11px;
}

.cd-pending-item { flex: 1; color: var(--ink); }
.cd-pending-reason { color: var(--faint); }
.cd-pending-conf { color: var(--gap); font-weight: 800; font-family: 'SF Mono', Menlo, monospace; }

.cd-action {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 9px 12px;
  border: 1px solid var(--line);
  border-radius: 9px;
  background: var(--line-soft);
  margin-bottom: 6px;
  font-size: 12px;
}

.cd-action-name { font-weight: 700; color: var(--good); flex: 1; }
.cd-action-trig { font-size: 10px; color: var(--muted); font-family: 'SF Mono', Menlo, monospace; }
.cd-action-st {
  font-size: 9px;
  font-weight: 800;
  padding: 2px 7px;
  border-radius: 4px;

  &.active { background: rgba(181, 122, 78, 0.14); color: var(--good); }
  &.draft { background: rgba(224, 148, 75, 0.14); color: var(--gap); }
}

.cd-flywheel {
  margin-top: 14px;
  padding: 9px 12px;
  border-radius: 9px;
  background: rgba(181, 122, 78, 0.05);
  border: 1px solid rgba(181, 122, 78, 0.15);
  font-size: 11px;
  color: var(--muted);
  line-height: 1.6;

  b { color: var(--graph); }
}

// ── 节点点击卡片 ──
.node-card {
  position: absolute;
  z-index: 20;
  min-width: 180px;
  max-width: 260px;
  padding: 14px 16px;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: var(--panel);
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.12);
}

.node-card-close {
  position: absolute;
  top: 8px;
  right: 10px;
  border: none;
  background: none;
  font-size: 16px;
  color: var(--muted);
  cursor: pointer;
  line-height: 1;

  &:hover { color: var(--ink); }
}

.node-card-label {
  font-size: 14px;
  font-weight: 800;
  color: var(--ink);
  margin-bottom: 6px;
  padding-right: 20px;
}

.node-card-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
  margin-bottom: 10px;
  font-size: 11px;
  color: var(--muted);

  .nc-health {
    padding: 1px 6px;
    border-radius: 99px;
    font-weight: 700;
    font-size: 10px;

    &.good { background: rgba(181, 122, 78, 0.12); color: var(--graph); }
    &.gap { background: rgba(224, 148, 75, 0.12); color: var(--gap); }
    &.missing { background: rgba(199, 107, 91, 0.12); color: var(--danger); }
  }

  .nc-type {
    padding: 1px 6px;
    border-radius: 99px;
    background: var(--line-soft);
    font-weight: 700;
    font-size: 10px;
  }
}

.node-card-enter {
  display: block;
  width: 100%;
  padding: 7px 12px;
  border: 1px solid var(--graph);
  border-radius: 8px;
  background: rgba(181, 122, 78, 0.08);
  color: var(--graph);
  font-size: 12px;
  font-weight: 700;
  cursor: pointer;
  text-align: center;
  transition: 0.12s;

  &:hover { background: rgba(181, 122, 78, 0.16); }
}
</style>
