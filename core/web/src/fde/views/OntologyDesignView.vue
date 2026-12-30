<template>
  <CompositeReview v-if="reviewing && CompositeReview" :draft="draft" :error="error" />
  <section v-else class="studio oma-page" aria-label="本体管理">
    <!-- Read-Only Historical Release Time-Machine Banner -->
    <div v-if="draft?.viewing_release" class="flat-banner release-time-banner" role="status">
      <div class="release-banner-text">
        <strong>
          只读历史快照回看：快照 #{{ draft.viewing_release.seq }} · v{{ draft.viewing_release.semver }}
          (<code>{{ draft.viewing_release.snapshot_digest.slice(0, 8) }}</code>)
        </strong>
        <span class="muted">
          当前线上生效版本为 v{{ draft.active_version || draft.version }}；回看模式下所有编辑按钮已锁定。
        </span>
      </div>
      <div class="row-actions">
        <button v-if="!isVersioningCatalog" type="button" class="oma-btn sm" @click="goToVersioning">
          对比与回滚 →
        </button>
        <button type="button" class="oma-btn sm primary" @click="switchReleaseView('')">
          返回当前工作草稿
        </button>
      </div>
    </div>

    <!-- ======================================================================= -->
    <!-- STATE 0: PALANTIR OMA GLOBAL VERSIONING, PROPOSALS & LOG OBJECTS        -->
    <!-- ======================================================================= -->
    <template v-if="isVersioningCatalog">
      <div v-if="error" role="alert" class="flat-banner warn">{{ error }}</div>
      <div v-if="loading && !draft" class="oma-empty" role="status">正在读取服务端本体版本与草稿契约…</div>
      <OntologyVersioningWorkbench
        v-else-if="draft"
        mode="global"
        :draft="draft"
        :releases="releases"
        :can-publish="canPublishLive"
        :loading="loading"
        @updated="onVersioningUpdated"
        @published="onPublished"
        @rolled-back="onRolledBack"
        @switch-release="switchReleaseView"
        @reset="editor = { action: 'reset' }"
        @refresh="load()"
        @open-entity="openEntityVersioning"
        @open-relation="openDefinition('relation', $event)"
      />
    </template>

    <!-- ======================================================================= -->
    <!-- STATE 1: PALANTIR OMA FULL-WIDTH BORDERLESS CATALOG TABLE               -->
    <!-- ======================================================================= -->
    <template v-else-if="!selected">
      <header class="oma-topbar">
        <div class="oma-title-wrap">
          <h1>{{ kind === 'struct' ? '结构体' : nouns[kind] + '类型' }}</h1>
          <span v-if="draft" class="oma-count">({{ visible.length }})</span>
          <span v-if="draft" class="oma-badge" :class="draft.dirty ? 'pending' : 'ok'">
            {{ draft.can_write ? (draft.dirty ? `草稿修订 ${draft.revision}` : '与生效模型一致') : '只读' }}
          </span>
          <button v-if="draft?.dirty" type="button" class="oma-btn" :aria-expanded="showChanges" @click="showChanges = !showChanges">
            {{ showChanges ? '收起改动' : `查看改动 (${changes.length})` }}
          </button>
        </div>

        <div class="oma-tools">
          <template v-if="kind === 'relation' && draft">
            <select v-model="filters.links.cardinality" class="oma-select" aria-label="按数量关系筛选">
              <option value="">全部数量关系 ({{ matchingLinks.length }})</option>
              <option v-for="choice in quantityFilters.filter(c => c.value)" :key="choice.value" :value="choice.value">
                {{ choice.label }} ({{ choice.count }})
              </option>
            </select>
            <select v-model="filters.links.method" class="oma-select" aria-label="按关联方式筛选">
              <option value="">全部关联方式</option>
              <option v-for="(name, key) in methods" :key="key" :value="key">{{ name }}</option>
              <option value="other">其他或未指定</option>
            </select>
            <select v-model="filters.links.status" class="oma-select" aria-label="按关系状态筛选">
              <option value="">全部状态</option>
              <option v-for="state in ['生效版本', '草稿', '待补定义', '待补数量关系']" :key="state" :value="state">{{ state }}</option>
            </select>
          </template>

          <label v-if="draft" class="oma-search">
            <svg aria-hidden="true" viewBox="0 0 24 24"><circle cx="10" cy="10" r="7" /><path d="m15 15 6 6" /></svg>
            <input
              ref="searchBox"
              v-model="filters[kind]"
              type="search"
              :placeholder="kind === 'relation' ? '搜索关系、两端对象或标识…' : '搜索名称或标识…'"
              aria-label="搜索名称或标识"
            />
          </label>

          <button
            v-if="kind === 'relation' && draft?.relations.some(r => r.source_check)"
            type="button"
            class="oma-btn"
            :aria-expanded="showChecks"
            @click="showChecks = !showChecks"
          >
            变更检查
          </button>
          <router-link
            v-if="reviewLinks && draft?.domain === reviewLinks.domain"
            class="oma-btn"
            :to="{ query: { ...route.query, review: reviewLinks.start } }"
          >
            {{ reviewLinks.label }}
          </router-link>
          <button v-if="draft" type="button" class="oma-btn" :disabled="loading" @click="goToVersioning">
            v{{ draft.active_version || draft.version || '0.1.0' }} · 历史快照 ({{ releases.length || 1 }})
          </button>
          <button v-if="draft?.can_write" type="button" class="oma-btn" :disabled="loading || downloading" @click="download">
            {{ downloading ? '导出中…' : '导出 YAML' }}
          </button>
          <button v-if="draft?.can_write && draft.dirty" type="button" class="oma-btn" :disabled="loading" @click="publishingDraft = true">
            预检并发布
          </button>
          <button type="button" class="oma-btn" :disabled="loading" @click="load()">刷新</button>
          <button
            v-if="draft?.can_write && (kind !== 'struct' || draft.structs.length)"
            type="button"
            class="oma-btn primary"
            :disabled="loading || (kind === 'relation' && !canCreateRelation)"
            @click="create(kind)"
          >
            ＋ 新建{{ nouns[kind] }}
          </button>
        </div>
      </header>

      <div v-if="error" role="alert" class="flat-banner warn">{{ error }}</div>
      <div v-if="loading && !draft" class="oma-empty" role="status">正在读取服务端草稿…</div>

      <template v-if="draft">
        <div v-if="showChanges && draft.dirty" class="flat-banner changes-strip">
          <div class="changes-chips">
            <span v-for="c in changePage.items" :key="c" class="oma-badge pending">{{ c }}</span>
          </div>
          <button v-if="draft.can_write" type="button" class="oma-btn danger" @click="editor = { action: 'reset' }">重置共享草稿</button>
        </div>
        <ListPagination v-if="showChanges && draft.dirty" v-bind="changePage.controls" label="草稿改动分页" />

        <section v-if="kind === 'relation' && showChecks" class="flat-banner review-strip" aria-label="关系变更检查">
          <div class="review-head">
            <strong>关联资源检查</strong>
            <button type="button" class="text" @click="showChecks = false">收起</button>
          </div>
          <p v-if="!checkPage.items.length" class="muted">当前检查没有返回待处理项。</p>
          <div v-else class="review-rows">
            <button v-for="(r, i) in checkPage.items" :key="r.key + i" type="button" class="review-item" @click="openDefinition('relation', r.key, r)">
              <span class="oma-badge pending">{{ r.source_check?.status === 'blocked' ? '需修正' : '提示' }}</span>
              <strong>{{ r.label }}</strong>
              <span class="muted">{{ r.source_check?.detail }}</span>
            </button>
          </div>
          <ListPagination v-bind="checkPage.controls" label="关系变更检查分页" />
        </section>

        <p v-if="kind === 'relation' && draft.can_write && !canCreateRelation" class="flat-banner">{{ upgradeNotice }}</p>
        <p v-if="selectionNotice" class="flat-banner" role="status">{{ selectionNotice }}</p>

        <div v-if="!visible.length" class="oma-empty" role="status">
          <strong v-if="hasFilters">没有匹配的{{ nouns[kind] }}定义</strong>
          <strong v-else>当前草稿暂无{{ nouns[kind] }}定义</strong>
          <button v-if="hasFilters && kind === 'relation'" type="button" class="oma-btn" @click="clearLinkFilters">清除筛选条件</button>
        </div>

        <template v-else>
          <div class="oma-table-wrap">
            <table class="oma-table" :aria-label="nouns[kind] + '定义检索表'">
              <thead>
                <tr>
                  <th>{{ nouns[kind] }}名称</th>
                  <template v-if="kind === 'entity'">
                    <th>主键标识</th>
                    <th>逻辑数据源</th>
                    <th>属性规模</th>
                    <th>关联关系与引用</th>
                    <th>状态</th>
                  </template>
                  <template v-else-if="kind === 'relation'">
                    <th>起点对象</th>
                    <th>数量关系</th>
                    <th>终点对象</th>
                    <th>关联方式与承载</th>
                    <th>状态</th>
                  </template>
                  <template v-else>
                    <th>来源性质</th>
                    <th>复合子字段</th>
                    <th>对象引用数</th>
                    <th>状态</th>
                  </template>
                  <th class="col-right">操作</th>
                </tr>
              </thead>
              <tbody>
                <tr
                  v-for="(item, i) in catalogPage.items"
                  :key="item.key + ':' + i"
                  :data-index="catalogPage.offset + i"
                  @click="openFromList(item, catalogPage.offset + i)"
                >
                  <td>
                    <div class="oma-name-cell">
                      <OntologyBadge :kind="item.key" :resource="kind === 'entity' ? 'object' : kind" :size="24" />
                      <div class="oma-name-stack">
                        <strong>{{ item.label }}</strong>
                        <code v-if="item.key !== item.label">{{ item.key }}</code>
                      </div>
                    </div>
                  </td>

                  <template v-if="'properties' in item">
                    <td>
                      <code class="pk-pill">
                        <svg v-if="item.primary_keys.length" aria-hidden="true" viewBox="0 0 16 16"><circle cx="5.5" cy="8.5" r="2.6" /><path d="M8 7.5h6v2h-2v2h-2v-2H8" /></svg>
                        {{ item.primary_keys.join(' + ') || '未指定' }}
                      </code>
                    </td>
                    <td>
                      <code v-if="item.data_source" class="oma-mono">{{ item.data_source }}</code>
                      <span v-else class="muted">待绑数据源</span>
                    </td>
                    <td>{{ item.properties.length }} 个属性</td>
                    <td>{{ relationCounts.get(item.key) || 0 }} 条关系{{ item.usages?.length ? ` · ${item.usages.length} 处引用` : '' }}</td>
                    <td>
                      <span class="oma-badge" :class="item.changed ? 'pending' : 'ok'">
                        {{ item.changed ? '草稿已改动' : '生效一致' }}
                      </span>
                    </td>
                  </template>

                  <template v-else-if="'cardinality' in item">
                    <td>
                      <span class="inline-endpoint">
                        <OntologyBadge v-if="endpointKeys(item, 'source')[0]" :kind="endpointKeys(item, 'source')[0]" :size="18" />
                        <span>{{ endpoint(item, 'source') }}</span>
                      </span>
                    </td>
                    <td>
                      <span class="oma-badge" :title="directionLabel(item.direction)">{{ cardinalityLabel(item.cardinality) }}</span>
                    </td>
                    <td>
                      <span class="inline-endpoint">
                        <OntologyBadge v-if="endpointKeys(item, 'target')[0]" :kind="endpointKeys(item, 'target')[0]" :size="18" />
                        <span>{{ endpoint(item, 'target') }}</span>
                      </span>
                    </td>
                    <td>
                      <span>{{ methodLabel(item) }}</span>
                      <code v-if="methodCarrier(item)" class="oma-mono carrier-sub"> · {{ methodCarrier(item) }}</code>
                    </td>
                    <td>
                      <span class="oma-badge" :class="item.changed ? 'pending' : 'ok'">{{ relationStatus(item) }}</span>
                    </td>
                  </template>

                  <template v-else>
                    <td>{{ item.builtin ? '平台内置 · 只读' : '领域自定义' }}</td>
                    <td>{{ item.fields.length }} 个字段</td>
                    <td>{{ item.references.length }} 处引用</td>
                    <td>
                      <span class="oma-badge" :class="item.changed ? 'pending' : 'ok'">
                        {{ item.changed ? '草稿已改动' : '已就绪' }}
                      </span>
                    </td>
                  </template>

                  <td class="col-right" @click.stop>
                    <div class="row-actions">
                      <router-link
                        v-if="'properties' in item"
                        class="oma-btn"
                        :to="{ name: 'CognitiveObjectExplorer', query: { ...workspaceQuery(route.query), type: item.key } }"
                      >
                        浏览实例 ↗
                      </router-link>
                      <button type="button" class="oma-btn" @click="openFromList(item, catalogPage.offset + i)">
                        打开 →
                      </button>
                    </div>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <ListPagination v-bind="catalogPage.controls" :label="nouns[kind] + '目录分页'" />
        </template>
      </template>
    </template>

    <!-- ======================================================================= -->
    <!-- STATE 2: PALANTIR OMA SINGLE-DEFINITION DETAIL (Sectioned via Left)     -->
    <!-- ======================================================================= -->
    <template v-else-if="draft && selected">
      <header class="oma-topbar">
        <div class="oma-title-wrap">
          <h1 ref="detailHeading" tabindex="-1">{{ activeDetailHeading }}</h1>
          <code class="oma-mono">{{ selected.key }}</code>
          <span class="oma-badge" :class="selected.changed ? 'pending' : 'ok'">
            {{ selected.changed ? '草稿已改动' : '与生效模型一致' }}
          </span>
        </div>

        <div class="oma-tools">
          <router-link
            v-if="entity"
            class="oma-btn"
            :to="{ name: 'CognitiveObjectExplorer', query: { ...workspaceQuery(route.query), type: entity.key } }"
          >
            浏览实例 ↗
          </router-link>
          <button
            v-if="entity && entityTab === 'properties' && draft.can_write"
            type="button"
            class="oma-btn primary"
            @click="create('property')"
          >
            ＋ 新增属性
          </button>
          <button
            v-if="draft.can_write && draft.dirty"
            type="button"
            class="oma-btn"
            :disabled="loading"
            @click="publishingDraft = true"
          >
            预检并发布
          </button>
          <template v-if="draft.can_write && !relation?.readonly && !struct?.builtin">
            <button type="button" class="oma-btn" @click="editSelected()">编辑{{ nouns[kind] }}</button>
            <button
              v-if="!struct?.references.length && !relation?.structure_lock"
              type="button"
              class="oma-btn danger"
              @click="remove(kind, selected)"
            >
              删除
            </button>
          </template>
        </div>
      </header>

      <div v-if="error" role="alert" class="flat-banner warn">{{ error }}</div>

      <!-- ── ENTITY DETAIL TABS ── -->
      <template v-if="entity">
        <!-- Entity Tab 1: 属性定义 -->
        <div v-if="entityTab === 'properties'" class="entity-props-tab">
          <div class="sub-filter-bar">
            <div class="sub-filter-left">
              <select v-model="propFilter" class="oma-select" aria-label="按属性约束筛选">
                <option value="all">全部属性 ({{ entity.properties.length }})</option>
                <option value="required">主键与必填 ({{ entityKeyOrRequiredCount }})</option>
                <option value="optional">可选属性 ({{ entity.properties.length - entityKeyOrRequiredCount }})</option>
              </select>
              <span class="muted">
                主键 <code>{{ entity.primary_keys.join(' + ') || '未指定' }}</code>
                <template v-if="entity.data_source"> · 数据源 <code>{{ entity.data_source }}</code></template>
              </span>
            </div>
            <label v-if="entity.properties.length" class="oma-search">
              <svg aria-hidden="true" viewBox="0 0 24 24"><circle cx="10" cy="10" r="7" /><path d="m15 15 6 6" /></svg>
              <input v-model="propSearch" type="search" aria-label="筛选属性名称或标识" placeholder="筛选属性名称或标识…" />
            </label>
          </div>

          <div class="oma-table-wrap">
            <table class="oma-table" aria-label="对象属性">
              <thead>
                <tr>
                  <th>名称与标识</th>
                  <th v-if="entity.data_source">来源列</th>
                  <th>类型</th>
                  <th>约束</th>
                  <th>历史留痕</th>
                  <th v-if="entityHasMaterials">来源材料</th>
                  <th v-if="draft.can_write" class="col-right">操作</th>
                </tr>
              </thead>
              <tbody v-for="p in detailProps.items" :key="p.key">
                <tr>
                  <td>
                    <div class="oma-name-stack">
                      <strong>{{ p.label }}</strong>
                      <code v-if="p.key !== p.label" :class="{ 'pk-code': entity.primary_keys.includes(p.key) }">{{ p.key }}</code>
                    </div>
                    <p v-if="cleanPropDescription(p.description)" class="prop-desc-line">{{ cleanPropDescription(p.description) }}</p>
                  </td>
                  <td v-if="entity.data_source"><code class="oma-mono">{{ p.source_column || '未映射' }}</code></td>
                  <td>
                    <button v-if="p.type === 'struct'" class="text struct-toggle" type="button"
                      :aria-expanded="expandedProperty === p.key" :aria-controls="'struct-fields-' + p.key"
                      :aria-label="(p.struct_ref || '结构体') + ' 子字段 · ' + p.key"
                      @click="expandedProperty = expandedProperty === p.key ? undefined : p.key">
                      <svg aria-hidden="true" width="14" height="14" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6"><path d="m6 3 5 5-5 5" /></svg>
                      {{ p.struct_ref || '未解析' }}
                    </button>
                    <button v-else-if="p.struct_ref" class="text" @click="openDefinition('struct', p.struct_ref)">{{ p.struct_ref }}{{ p.type === 'struct[]' ? '[]' : '' }}</button>
                    <div v-else class="type-cell">
                      <code class="type-pill">{{ p.type }}</code>
                      <router-link
                        v-if="p.term_ref"
                        class="vt-chip"
                        :title="`关联业务术语 · ${p.term_ref}`"
                        :to="{ name: 'CognitiveGlossary', query: { ...workspaceQuery(route.query), tab: 'compliance' } }"
                      >
                        <OntologyBadge :kind="p.term_ref" resource="property" :size="15" />
                        <span>{{ p.term_ref }}</span>
                      </router-link>
                    </div>
                  </td>
                  <td>
                    <span v-if="entity.primary_keys.includes(p.key)" class="oma-badge ok">主键</span>
                    <span v-else-if="p.required" class="oma-badge pending">必填</span>
                    <span v-else class="muted">可选</span>
                    <span v-if="p.key === entity.primary_display" class="oma-badge">标题</span>
                    <span v-if="propertyUsageSummary(p.key)" class="oma-badge" :title="propertyUsageSummary(p.key)!.title">{{ propertyUsageSummary(p.key)!.label }}</span>
                  </td>
                  <td>
                    <span v-if="entity.primary_keys.includes(p.key)" class="muted">主键不可变</span>
                    <button
                      v-else-if="entityLogForProp(p.key)"
                      type="button"
                      class="oma-link-btn"
                      @click="entityTab = 'versioning'"
                    >
                      已留痕 · {{ entityLogForProp(p.key)!.id }}
                    </button>
                    <button
                      v-else-if="p.enum_values?.length"
                      type="button"
                      class="oma-link-btn"
                      @click="entityTab = 'versioning'"
                    >
                      可配状态留痕 →
                    </button>
                    <span v-else class="muted" title="采信事实走 Fact 替代链；通用标量列留痕待实现">标量留痕待实现</span>
                  </td>
                  <td v-if="entityHasMaterials">
                    <div v-if="propMaterials(p.description).length" class="mat-chips">
                      <code v-for="m in propMaterials(p.description)" :key="m" class="mat-chip">{{ m }}</code>
                    </div>
                    <span v-else class="muted">—</span>
                  </td>
                  <td v-if="draft.can_write" class="col-right">
                    <div class="row-actions">
                      <router-link v-if="reviewLinks && draft.domain === reviewLinks.domain && reviewTarget(entity.key, p)" class="oma-btn"
                        :to="{ query: { ...route.query, review: reviewTarget(entity.key, p) } }">{{ reviewLinks.mapping }}</router-link>
                      <button type="button" class="oma-btn" :aria-label="'编辑属性 ' + p.key" @click="editProperty(p)">编辑</button>
                      <button v-if="!entity.primary_keys.includes(p.key) && !p.source_column && p.key !== entity.primary_display" type="button" class="oma-btn danger"
                        :aria-label="'删除属性 ' + p.key" @click="remove('property', p)">删除</button>
                    </div>
                  </td>
                </tr>
                <tr v-if="p.type === 'struct'" v-show="expandedProperty === p.key" :id="'struct-fields-' + p.key" class="struct-row">
                  <td :colspan="propertyColumnCount">
                    <StructFieldSummary v-if="expandedProperty === p.key" :definition="draft.structs.find(s => s.key === p.struct_ref)"
                      :reference="p.struct_ref" :required="p.required">
                      <button type="button" class="text" @click="openDefinition('struct', p.struct_ref)">查看定义</button>
                    </StructFieldSummary>
                  </td>
                </tr>
              </tbody>
              <tbody v-if="!entity.properties.length"><tr><td :colspan="propertyColumnCount" class="empty">暂无属性</td></tr></tbody>
              <tbody v-else-if="!filteredEntityProps.length"><tr><td :colspan="propertyColumnCount" class="empty">没有匹配当前筛选条件的属性</td></tr></tbody>
            </table>
          </div>
          <ListPagination v-bind="detailProps.controls" label="对象属性分页" />
        </div>

        <!-- Entity Tab 2: 概览与数据源 -->
        <div v-else-if="entityTab === 'overview'" class="oma-section-body" aria-label="对象概览与数据源">
          <div class="oma-kv-table">
            <div class="oma-kv-cell">
              <span>对象显示名称</span>
              <b>{{ entity.label }}</b>
            </div>
            <div class="oma-kv-cell">
              <span>API 标识</span>
              <code>{{ entity.key }}</code>
            </div>
            <div class="oma-kv-cell">
              <span>主键标识 (Primary Key)</span>
              <code>{{ entity.primary_keys.join(' + ') || '未指定' }}</code>
            </div>
            <div class="oma-kv-cell">
              <span>标题显示字段 (Title)</span>
              <code>{{ entity.primary_display || '默认主键' }}</code>
            </div>
            <div class="oma-kv-cell">
              <span>绑定逻辑底表</span>
              <code>{{ entity.data_source || '未绑定物理数据源' }}</code>
            </div>
            <div class="oma-kv-cell">
              <span>属性与关联规模</span>
              <b>{{ entity.properties.length }} 属性（{{ entityRequiredPropCount }} 必填） · {{ connected.length }} 关系</b>
            </div>
          </div>

          <div class="flat-desc-block">
            <span class="muted">业务语义说明</span>
            <p>{{ entity.description || '尚未填写对象业务说明，可点击右上角「编辑对象」补充定义。' }}</p>
          </div>
        </div>

        <!-- Entity Tab 3: 关系与实现接口 -->
        <div v-else-if="entityTab === 'relations'" class="oma-section-body" aria-label="关联关系与实现接口">
          <div class="section-head">
            <h3>实现接口契约 <span class="oma-count">({{ entity.implements?.length || 0 }})</span></h3>
            <div v-if="draft.can_write" class="row-actions">
              <button type="button" class="oma-btn" @click="openInterfaceModal('catalog')">接口契约库 ({{ draft.interfaces?.length ?? 0 }})</button>
              <button type="button" class="oma-btn primary" @click="openInterfaceModal('bind')">＋ 绑定实现接口</button>
            </div>
          </div>
          <div class="iface-bindings">
            <div v-for="impl in entity.implements || []" :key="impl.key" class="iface-card">
              <div class="iface-card-main">
                <OntologyBadge :kind="impl.key" resource="interface" :size="24" />
                <div class="iface-card-body">
                  <div class="iface-card-title">
                    <strong>{{ impl.label }}</strong>
                    <code v-if="impl.key !== impl.label">{{ impl.key }}</code>
                  </div>
                  <div v-if="Object.keys(impl.property_bindings || {}).length" class="binding-pills">
                    <span v-for="(targetProp, sharedProp) in impl.property_bindings" :key="sharedProp" class="binding-pill">
                      <code>{{ sharedProp }}</code> → <strong>{{ targetProp }}</strong>
                    </span>
                  </div>
                </div>
              </div>
              <div v-if="draft.can_write" class="iface-card-actions">
                <button type="button" class="oma-btn" :aria-label="'配置接口绑定 ' + impl.key" @click="openInterfaceModal('bind', impl.key)">配置映射</button>
                <button type="button" class="oma-btn danger" :aria-label="'解除接口实现 ' + impl.key" @click="unbindInterface(impl)">解除实现</button>
              </div>
            </div>
            <p v-if="!entity.implements?.length" class="muted">当前对象尚未实现接口契约。{{ draft.can_write ? '可点击「＋ 绑定实现接口」将共享属性映射到当前对象属性。' : '' }}</p>
          </div>

          <div class="section-head">
            <h3>关联关系边 <span class="oma-count">({{ connected.length }})</span></h3>
            <button v-if="draft.can_write" type="button" class="oma-btn" :disabled="!canCreateRelation" @click="create('relation')">＋ 新建关系</button>
          </div>
          <div v-if="connected.length" class="oma-table-wrap">
            <table class="oma-table" aria-label="对象关联关系表">
              <thead>
                <tr>
                  <th>关系名称</th>
                  <th>起点 → 终点</th>
                  <th>数量基数</th>
                  <th>承载方式</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="(r, index) in detailLinks.items" :key="r.key + index" @click="openDefinition('relation', r.key, r)">
                  <td>
                    <div class="oma-name-cell">
                      <OntologyBadge :kind="r.key" resource="relation" :size="20" />
                      <div class="oma-name-stack">
                        <strong>{{ r.label }}</strong>
                        <code>{{ r.key }}</code>
                      </div>
                    </div>
                  </td>
                  <td>
                    <span class="inline-endpoint">
                      <OntologyBadge v-if="endpointKeys(r, 'source')[0]" :kind="endpointKeys(r, 'source')[0]" :size="16" />
                      <span>{{ endpoint(r, 'source') }}</span>
                      <span>{{ directionSymbol(r.direction) }}</span>
                      <OntologyBadge v-if="endpointKeys(r, 'target')[0]" :kind="endpointKeys(r, 'target')[0]" :size="16" />
                      <span>{{ endpoint(r, 'target') }}</span>
                    </span>
                  </td>
                  <td><span class="oma-badge">{{ cardinalityLabel(r.cardinality) }}</span></td>
                  <td><code class="oma-mono">{{ methodCarrier(r) || methodLabel(r) }}</code></td>
                </tr>
              </tbody>
            </table>
          </div>
          <p v-else class="muted">还没有与此对象关联的关系。</p>
          <ListPagination v-bind="detailLinks.controls" label="关联关系分页" />
        </div>

        <!-- Entity Tab 4: 下游消费血缘 -->
        <div v-else-if="entityTab === 'usages'" class="oma-section-body" aria-label="下游消费血缘">
          <EntityUsagesPanel :entity="entity" />
        </div>

        <!-- Entity Tab 5: 版本与历史留痕 -->
        <OntologyVersioningWorkbench
          v-else-if="entityTab === 'versioning'"
          mode="entity"
          :draft="draft"
          :entity="entity"
          :loading="loading"
          @updated="onVersioningUpdated"
          @published="onPublished"
        />
      </template>

      <!-- ── STRUCT DETAIL TABS ── -->
      <template v-else-if="struct">
        <div v-if="structTab === 'fields'">
          <div class="oma-table-wrap">
            <table class="oma-table" aria-label="结构体字段">
              <thead>
                <tr>
                  <th>字段标识与说明</th>
                  <th>数据类型</th>
                  <th>必填约束</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="f in detailFields.items" :key="f.key">
                  <td>
                    <div class="oma-name-stack">
                      <strong>{{ f.key }}</strong>
                      <span v-if="f.description" class="muted">{{ f.description }}</span>
                    </div>
                  </td>
                  <td>
                    <button v-if="f.struct_ref" type="button" class="text" @click="openDefinition('struct', f.struct_ref)">
                      {{ f.struct_ref }}{{ f.type === 'struct[]' ? '[]' : '' }}
                    </button>
                    <code v-else class="oma-mono">{{ f.type }}</code>
                  </td>
                  <td>{{ f.required ? '必填' : '可选' }}</td>
                </tr>
              </tbody>
            </table>
          </div>
          <ListPagination v-bind="detailFields.controls" label="结构体字段分页" />
        </div>

        <div v-else class="oma-section-body" aria-label="结构体引用位置">
          <div class="linked">
            <code v-for="(refItem, i) in detailRefs.items" :key="i">{{ refItem }}</code>
            <p v-if="!struct.references.length" class="muted">暂无引用。可在对象的「新增属性」中选择此结构体。</p>
            <p v-else-if="!struct.builtin" class="muted">引用期间可补充可选字段和修改说明。删除前请先解除引用。</p>
          </div>
          <ListPagination v-bind="detailRefs.controls" label="结构体引用分页" />
        </div>
      </template>

      <!-- ── RELATION DETAIL ── -->
      <div v-else-if="relation" class="oma-section-body">
        <RelationDetails
          :key="relation.key"
          :relation="relation"
          :draft="draft"
          @choose-method="editSelected(true)"
          @saved="onSaved($event, { kind: 'relation', action: 'update', key: relation.key })"
          @entity="openDefinition('entity', $event)"
          @relation="openDefinition('relation', $event.key, $event)"
        />
      </div>
    </template>

    <template v-if="draft">
      <ObjectTypeWizard v-if="draft.object_wizard && editor?.action === 'create' && editor.kind === 'entity'"
        :draft="draft" @close="editor = null" @saved="onSaved" @reviewed="onReviewed" />
      <RelationWizard v-else-if="draft.relation_design && editor && editor.action !== 'reset' && editor.kind === 'relation' && editor.action !== 'delete'"
        :draft="draft" :command="editor" :choose-first="chooseFirst" @close="editor = null" @saved="onSaved" @reviewed="onReviewed" />
      <OntologyDesignEditor v-else-if="editor" :draft="draft" :command="editor" @close="editor = null"
        @saved="onSaved" @reviewed="onReviewed" />
      <EntityInterfaceModal
        v-if="interfaceModal"
        :draft="draft"
        :entity="entity"
        :initial-mode="interfaceModal.mode"
        :initial-interface-key="interfaceModal.interfaceKey"
        @close="interfaceModal = null"
        @saved="onSaved"
      />
      <OntologyPublishModal v-if="publishingDraft" :draft="draft" @close="publishingDraft = false" @published="onPublished" />
    </template>
  </section>
</template>

<script setup lang="ts">
import EntityInterfaceModal from '../components/EntityInterfaceModal.vue'
import EntityUsagesPanel from '../components/EntityUsagesPanel.vue'
import OntologyBadge from '../components/OntologyBadge.vue'
import OntologyPublishModal from '../components/OntologyPublishModal.vue'
import OntologyVersioningWorkbench from '../components/OntologyVersioningWorkbench.vue'
import RelationDetails from '../components/RelationDetails.vue'
import RelationWizard from '../components/RelationWizard.vue'
import { useOntologyDetailNav } from '../composables/ontologyDetailNav'
import { cardinalities, cardinalityFilterKey, cardinalityLabel, directionLabel, directionSymbol, endpointKeys, methods, methodLabel, linkMethod, relationStatus } from '../composables/relationDesign'
import { workspaceQuery } from '../composables/workspaceQuery'
import ListPagination from '../components/ListPagination.vue'
import { useLocalList } from '../composables/useLocalList'
import { computed, defineAsyncComponent, inject, nextTick, onBeforeUnmount, onMounted, reactive, ref, shallowRef, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useMessage } from 'naive-ui'
import OntologyDesignEditor from '../components/OntologyDesignEditor.vue'
import ObjectTypeWizard from '../components/ObjectTypeWizard.vue'
import StructFieldSummary from '../components/StructFieldSummary.vue'
import { catalogFiltersKey, definitionCategory, definitionCountsKey, emptyCatalogFilters, emptyOntologyVersionBar, ontologyVersionBarKey, resourceCountsKey, syncOntologyDraftCounts } from '../composables/ontologyNavigation'
import { draftSelectionKey } from '../composables/draftSelection'
import { DesignError, downloadOntologyDraft, getOntologyDraft, listOntologyReleases, type Command, type Definition, type DesignEntity, type DesignRelation, type DesignStruct,
  type DesignProperty, type EntityInterfaceBinding, type Kind, type OntologyDraft, type PublishOntologyResponse, type ReleaseSummary, type RollbackOntologyResponse } from '../api/ontologyDesign.api'

type CatalogKind = 'entity' | 'relation' | 'struct'
type Entry = DesignEntity | DesignRelation | DesignStruct
const nouns = { entity: '对象', relation: '关系', struct: '结构体' }
const route = useRoute()
const router = useRouter()
const reviewLinks = import.meta.env.DEV ? { domain: 'reference', start: 'money', label: '复合值评审', mapping: '映射评审' } : null
const CompositeReview = import.meta.env.DEV
  ? defineAsyncComponent(() => import('../components/composite/CompositeReview.vue')) : null
const reviewing = computed(() => import.meta.env.DEV && ['money', 'leases', 'truth', 'version'].includes(String(route.query.review)))
function reviewTarget(owner: string, property: DesignProperty) {
  if (!import.meta.env.DEV) return
  if (owner === 'Organization' && property.key === 'registered_capital' && property.struct_ref === 'Money') return 'money'
  if (owner === 'Asset' && property.key === 'leases' && property.type === 'struct[]') return 'leases'
}
const message = useMessage()
const draftSelection = inject(draftSelectionKey)
const draft = shallowRef<OntologyDraft>()
const releases = shallowRef<ReleaseSummary[]>([])
const canPublishLive = ref(false)
const counts = inject(definitionCountsKey)
const resourceCounts = inject(resourceCountsKey)
const versionBar = inject(ontologyVersionBarKey, emptyOntologyVersionBar())
const releaseQuery = computed(() => (typeof route.query.release === 'string' ? route.query.release.trim() : ''))

function syncVersionBarState(doc?: OntologyDraft, relItems?: ReleaseSummary[], draftDirtyOverride?: boolean, draftRevOverride?: number) {
  const list = relItems ?? releases.value
  if (resourceCounts) {
    resourceCounts.versions = list.length || (doc ? 1 : undefined)
  }
  if (!doc) return
  versionBar.domain = doc.domain
  versionBar.activeVersion = doc.active_version || doc.version
  versionBar.activeBase = doc.active_base || doc.base
  versionBar.draftDirty = draftDirtyOverride ?? (doc.viewing_release ? versionBar.draftDirty : doc.dirty)
  versionBar.draftRevision = draftRevOverride ?? (doc.viewing_release ? versionBar.draftRevision : doc.revision)
  versionBar.viewingDigest = doc.viewing_release?.snapshot_digest ?? ''
  versionBar.viewingVersion = doc.viewing_release?.semver ?? ''
  versionBar.releases = list.map(r => ({
    seq: r.seq,
    snapshot_digest: r.snapshot_digest,
    semver: r.semver,
    release_kind: r.release_kind,
    active: r.active,
  }))
}

watch(draft, doc => {
  if (!doc) {
    if (counts) counts.value = undefined
    return
  }
  syncOntologyDraftCounts(doc, counts, resourceCounts)
  syncVersionBarState(doc)
})
const selected = shallowRef<Entry>()
const expandedProperty = ref<string>()
type EntityDetailTab = 'properties' | 'overview' | 'relations' | 'usages' | 'versioning'
type StructDetailTab = 'fields' | 'refs'
const entityTab = ref<EntityDetailTab>('properties')
const structTab = ref<StructDetailTab>('fields')
const isVersioningCatalog = computed(() => !selected.value && route.query.category === 'versions')
const kind = ref<CatalogKind>(definitionCategory(route.query))
const filters = inject(catalogFiltersKey, () => reactive(emptyCatalogFilters()), true)
const searchBox = ref<HTMLInputElement>()
const detailHeading = ref<HTMLElement>()
let lastRow: { kind: CatalogKind; key: string; index: number; scroll: number } | undefined
const loading = ref(false)
const downloading = ref(false)
const publishingDraft = ref(false)
const interfaceModal = ref<{ mode: 'bind' | 'catalog' | 'define'; interfaceKey?: string } | null>(null)
const error = ref('')
const editor = ref<Command | null>(null)
const showChanges = ref(false)
const selectionNotice = ref('')
let active = true
onBeforeUnmount(() => {
  active = false
  if (counts) counts.value = undefined
  if (draftSelection) draftSelection.value = undefined
})
const entity = computed(() => selected.value && 'properties' in selected.value ? selected.value : undefined)
const propFilter = ref<'all' | 'required' | 'optional'>('all')
const propSearch = ref('')
function propMaterials(desc?: string): string[] {
  if (!desc) return []
  return Array.from(new Set(desc.match(/\bM\d{2,3}\b/g) ?? []))
}
function cleanPropDescription(desc?: string): string {
  if (!desc) return ''
  const stripped = desc.replace(/^(?:来源材料|参考材料)\s*[：:]?\s*(?:M\d{2,3}[\s、,，/]*)+$/u, '').trim()
  return stripped
}
const entityHasMaterials = computed(() => !!entity.value?.properties.some(p => propMaterials(p.description).length > 0))
const entityKeyOrRequiredCount = computed(() => {
  const e = entity.value
  if (!e) return 0
  return e.properties.filter(p => p.required || e.primary_keys.includes(p.key)).length
})
const entityRequiredPropCount = computed(() => {
  const e = entity.value
  if (!e) return 0
  return e.properties.filter(p => p.required && !e.primary_keys.includes(p.key)).length
})
const filteredEntityProps = computed(() => {
  const all = entity.value?.properties ?? []
  const pks = entity.value?.primary_keys ?? []
  const byConstraint = propFilter.value === 'required'
    ? all.filter(p => p.required || pks.includes(p.key))
    : propFilter.value === 'optional'
      ? all.filter(p => !p.required && !pks.includes(p.key))
      : all
  const q = propSearch.value.trim().toLowerCase()
  if (!q) return byConstraint
  return byConstraint.filter(p =>
    [p.label, p.key, p.type, p.struct_ref, p.term_ref, p.source_column, p.description]
      .some(v => v?.toLowerCase().includes(q)),
  )
})
const propertyColumnCount = computed(() =>
  4 + Number(!!entity.value?.data_source) + Number(entityHasMaterials.value) + Number(!!draft.value?.can_write),
)
function entityLogForProp(propKey: string) {
  const entKey = entity.value?.key
  if (!entKey) return undefined
  return draft.value?.log_object_types?.find(
    l => l.source.namespace === 'domain' && l.source.object_type === entKey && l.source.property === propKey,
  )
}
const entityLogCount = computed(() => {
  const entKey = entity.value?.key
  if (!entKey) return 0
  return (draft.value?.log_object_types ?? []).filter(l => l.source.object_type === entKey).length
})
function propertyUsageSummary(propKey: string): { label: string; title: string } | undefined {
  const usages = entity.value?.usages
  if (!usages?.length) return undefined
  const matched = usages.filter(u =>
    u.fields?.some(f => f === propKey || f.startsWith(propKey + '.')),
  )
  if (!matched.length) return undefined
  const views = matched.filter(u => u.kind === 'view').length
  const label = views === matched.length ? `视图 · ${views}` : `引用 · ${matched.length}`
  return {
    label,
    title: '被引用：' + matched.map(u => u.label).join('、'),
  }
}
watch(expandedProperty, async key => {
  if (!key) return
  await nextTick()
  document.getElementById('struct-fields-' + key)?.scrollIntoView({ block: 'nearest', inline: 'nearest' })
})
const relation = computed(() => selected.value && 'cardinality' in selected.value ? selected.value : undefined)
const ambiguousRelation = computed(() => !!relation.value && draft.value?.relations.filter(r => r.key === relation.value?.key).length !== 1)
const struct = computed(() => selected.value && 'fields' in selected.value ? selected.value : undefined)
const canCreateRelation = computed(() => !!(draft.value?.relation_design && draft.value.relation_contract))
const upgradeNotice = '当前服务无法保存完整的关系方向与双向名称。请升级本体服务后再新建关系。'
const quantityFilters = computed(() => {
  const links = matchingLinks.value
  const counts = new Map<string, number>()
  for (const link of links) {
    const code = cardinalityFilterKey(link.cardinality)
    counts.set(code, (counts.get(code) ?? 0) + 1)
  }
  const options = [{ value: '', label: '全部', count: links.length },
    ...Object.keys(cardinalities).map(value => ({ value, label: cardinalityLabel(value), count: counts.get(value) ?? 0 }))]
  if (counts.has('unset') || filters.links.cardinality === 'unset') {
    options.push({ value: 'unset', label: '待补数量关系', count: counts.get('unset') ?? 0 })
  }
  return options
})
const connected = computed(() => draft.value?.relations.filter(r =>
  [r.source, r.target].some(side => side.split(' / ').includes(entity.value?.key ?? ''))) ?? [])
const changes = computed(() => {
  const d = draft.value
  if (!d) return []
  return [
    ...d.entities.filter(e => e.changed).map(e => '对象 · ' + e.label),
    ...d.relations.filter(r => r.changed).map(r => '关系 · ' + r.label),
    ...d.structs.filter(s => s.changed).map(s => '结构体 · ' + s.label),
    ...(d.interfaces ?? []).filter(i => i.changed).map(i => '接口 · ' + i.label),
    ...(d.actions ?? []).filter(a => a.changed).map(a => '行动 · ' + a.label),
    ...(d.journeys ?? []).filter(j => j.changed).map(j => '旅程 · ' + j.label),
    ...(d.log_object_types ?? []).filter(l => !(d.published_log_ids ?? []).includes(l.id)).map(l => '日志留痕 · ' + l.id),
    ...(d.changed_templates ?? []).map(k => '分析模板 · ' + (d.graph_templates?.find(t => t.id === k)?.label || k)),
    ...(d.removed_structs ?? []).map(k => '已删除结构体 · ' + k),
    ...(d.removed_interfaces ?? []).map(k => '已删除接口 · ' + k),
    ...(d.removed_actions ?? []).map(k => '已删除行动 · ' + k),
    ...(d.removed_journeys ?? []).map(k => '已删除旅程 · ' + k),
    ...(d.removed_entities ?? []).map(k => '已删除对象 · ' + k),
    ...(d.removed_relations ?? []).map(k => '已删除关系 · ' + k)
  ]
})
const list = (which: CatalogKind): Entry[] => (which === 'struct' ? draft.value?.structs : which === 'entity' ? draft.value?.entities : draft.value?.relations) ?? []
const entityLabels = computed(() => new Map(draft.value?.entities.map(e => [e.key, e.label])))
const endpoint = (r: DesignRelation, side: 'source' | 'target') =>
  endpointKeys(r, side).map(k => entityLabels.value.get(k) ?? k).join(' / ')
function methodCarrier(r: DesignRelation): string {
  const m = r.mapping
  if (!m) return ''
  if (m.mode === 'join_table') return m.dataset || ''
  if (m.mode === 'backing_object') return m.bridge_entity || ''
  if (m.mode === 'foreign_key' && m.source_field) return `${m.source_field}→${m.target_field || ''}`
  return ''
}
const hasFilters = computed(() => !!filters[kind.value].trim() || (kind.value === 'relation' && Object.values(filters.links).some(Boolean)))
function clearLinkFilters() {
  filters.relation = ''
  filters.links = emptyCatalogFilters().links
}
const showChecks = ref(false)
const checkPage = useLocalList(() => (draft.value?.relations ?? []).filter(r =>
  r.source_check?.status === 'warning' || r.source_check?.status === 'blocked'), () => draft.value?.revision)
const matchingLinks = computed(() => {
  const term = filters.relation.trim().toLowerCase()
  const { method, status } = filters.links
  return (draft.value?.relations ?? []).filter(item => {
    if (method && method !== (linkMethod(item) || 'other')) return false
    if (status && status !== relationStatus(item)) return false
    return !term || [item.label, item.key, item.source, item.target, endpoint(item, 'source'), endpoint(item, 'target'),
      item.forward_label, item.reverse_label, item.forward_api, item.reverse_api, cardinalityLabel(item.cardinality),
      item.mapping?.dataset, item.mapping?.bridge_entity, methodLabel(item)].join(' ').toLowerCase().includes(term)
  })
})
const visible = computed<Entry[]>(() => {
  if (kind.value === 'relation') {
    const code = filters.links.cardinality
    return code ? matchingLinks.value.filter(item => code === cardinalityFilterKey(item.cardinality)) : matchingLinks.value
  }
  const term = filters[kind.value].trim().toLowerCase()
  return list(kind.value).filter(item => (item.label + ' ' + item.key).toLowerCase().includes(term))
})
function pageFor(category: CatalogKind) {
  return useLocalList(() => category === kind.value ? visible.value : [],
    () => category === 'relation' ? JSON.stringify([filters.relation, filters.links]) : filters[category], () => filters.pages[category])
}
const catalogs = { entity: pageFor('entity'), relation: pageFor('relation'), struct: pageFor('struct') }
const catalogPage = computed(() => catalogs[kind.value])
const changePage = useLocalList(() => changes.value, () => draft.value?.revision)
const detailPropPageState = reactive({ offset: 0, limit: 10 })
const detailProps = useLocalList(() => filteredEntityProps.value, () => [entity.value?.key, propFilter.value, propSearch.value], () => detailPropPageState)
const detailLinks = useLocalList(() => connected.value, () => entity.value?.key)
const detailFields = useLocalList(() => struct.value?.fields ?? [], () => struct.value?.key)
const detailRefs = useLocalList(() => struct.value?.references ?? [], () => struct.value?.key)
watch(() => entity.value?.key, () => {
  propFilter.value = 'all'
  propSearch.value = ''
  entityTab.value = 'properties'
})
watch(() => struct.value?.key, () => {
  structTab.value = 'fields'
})
watch([() => entity.value?.key, () => route.query.focusProperty], async ([owner, field]) => {
  if (field && owner === route.query.copilotEntity) {
    entityTab.value = 'properties'
    if (propFilter.value !== 'all' || propSearch.value !== '') {
      propFilter.value = 'all'
      propSearch.value = ''
      await nextTick()
    }
    detailProps.reveal(entity.value?.properties.findIndex(p => p.key === field) ?? -1)
  }
}, { flush: 'post' })

const activeDetailHeading = computed(() => {
  if (entity.value) {
    switch (entityTab.value) {
      case 'properties': return '属性定义'
      case 'overview': return '概览与数据源'
      case 'relations': return '关系与实现接口'
      case 'usages': return '下游消费血缘'
      case 'versioning': return '版本与历史留痕'
    }
  }
  if (struct.value) {
    return structTab.value === 'fields' ? '结构体子字段' : '对象引用位置'
  }
  return relation.value?.label || '关系契约详情'
})

useOntologyDetailNav(() => {
  if (reviewing.value || !selected.value) return null
  if (entity.value) {
    const e = entity.value
    return {
      backLabel: '返回对象类型',
      title: e.label,
      subtitle: e.key,
      badgeKind: e.key,
      badgeResource: 'object',
      statusLabel: e.changed ? '草稿已改动' : '生效一致',
      statusTone: e.changed ? 'pending' : 'ok',
      tabs: [
        { id: 'properties', label: '属性定义', count: e.properties.length, icon: 'M3 5h18v14H3zM3 10h18M9 10v9' },
        { id: 'overview', label: '概览与数据源', icon: 'M4 6h16M4 12h16M4 18h10' },
        { id: 'relations', label: '关系与实现接口', count: connected.value.length + (e.implements?.length || 0), icon: 'M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71M14 11a5 5 0 0 0-7.54-.54l-3 3a5 5 0 0 0 7.07 7.07l1.71-1.71' },
        { id: 'versioning', label: '版本与历史留痕', count: entityLogCount.value, icon: 'M6 3v12M18 9a3 3 0 1 0 0-6 3 3 0 0 0 0 6ZM6 21a3 3 0 1 0 0-6 3 3 0 0 0 0 6Zm12-12a9 9 0 0 1-9 9' },
        { id: 'usages', label: '下游消费血缘', count: e.usages?.length || 0, icon: 'M22 12h-4l-3 9L9 3l-3 9H2' },
      ],
      activeTab: entityTab.value,
      onBack: () => setSelection('entity'),
      onSelectTab: (tabId: string) => {
        entityTab.value = tabId as EntityDetailTab
      },
    }
  }
  if (relation.value) {
    const r = relation.value
    return {
      backLabel: '返回关系类型',
      title: r.label,
      subtitle: r.key,
      badgeKind: r.key,
      badgeResource: 'relation',
      statusLabel: relationStatus(r),
      statusTone: r.changed ? 'pending' : 'ok',
      tabs: [
        { id: 'contract', label: '关联映射与边属性', icon: 'M10 13a5 5 0 0 0 7.54.54l3-3a5 5 0 0 0-7.07-7.07l-1.72 1.71' },
      ],
      activeTab: 'contract',
      onBack: () => setSelection('relation'),
      onSelectTab: () => {},
    }
  }
  if (struct.value) {
    const s = struct.value
    return {
      backLabel: '返回结构体',
      title: s.label,
      subtitle: s.key,
      badgeKind: s.key,
      badgeResource: 'struct',
      statusLabel: s.builtin ? '内置只读' : '自定义',
      statusTone: s.changed ? 'pending' : 'ok',
      tabs: [
        { id: 'fields', label: '结构体子字段', count: s.fields.length, icon: 'M3 5h18v14H3zM3 10h18' },
        { id: 'refs', label: '对象引用位置', count: s.references.length, icon: 'M22 12h-4l-3 9L9 3l-3 9H2' },
      ],
      activeTab: structTab.value,
      onBack: () => setSelection('struct'),
      onSelectTab: (tabId: string) => {
        structTab.value = tabId as StructDetailTab
      },
    }
  }
  return null
})

const relationCounts = computed(() => {
  const counts = new Map<string, number>()
  for (const r of draft.value?.relations ?? []) {
    for (const key of new Set([...r.source.split(' / '), ...r.target.split(' / ')])) {
      counts.set(key, (counts.get(key) ?? 0) + 1)
    }
  }
  return counts
})

function openFromList(item: Entry, index: number) {
  lastRow = { kind: kind.value, key: item.key, index, scroll: window.scrollY }
  openDefinition(kind.value, item.key, item)
}

watch(selected, async (next, previous) => {
  if (loading.value || !draft.value || editor.value) return
  await nextTick()
  if (next) {
    if (previous && previous.key === next.key) return
    detailHeading.value?.focus({ preventScroll: true })
    window.scrollTo(0, 0)
  } else if (previous) {
    const row = lastRow?.kind === kind.value && visible.value[lastRow.index]?.key === lastRow.key ? lastRow : undefined
    const target = row && document.querySelector<HTMLElement>('[data-index="' + row.index + '"]')
    window.scrollTo(0, row?.scroll ?? 0)
    const focusTarget = target ?? searchBox.value
    focusTarget?.focus({ preventScroll: true })
    lastRow = undefined
  }
})

function openDefinition(which: CatalogKind, key?: string, exact?: Entry) {
  if (exact) setSelection(which, exact, '', 'push')
  else select(which, key, 'push')
}

// Only deliberate navigation adds history. Refreshing, saving and normalising
// legacy actions must not reopen an editor when the user presses Back.
function select(which: CatalogKind, key?: string, history: 'push' | 'replace' = 'replace') {
  const matches = key ? list(which).filter(e => e.key === key) : []
  if (key && matches.length !== 1) {
    setSelection(which, undefined, '所选定义已删除或无法唯一定位，请在目录中重新选择。')
    return
  }
  setSelection(which, matches[0], '', history)
}

function setSelection(which: CatalogKind, entry?: Entry, notice = '', history: 'push' | 'replace' = 'replace') {
  expandedProperty.value = undefined
  if (notice) {
    filters[which] = ''
    if (which === 'relation') clearLinkFilters()
    lastRow = undefined
  }
  kind.value = which
  selectionNotice.value = notice
  selected.value = entry
  const id = entry?.key
  const ambiguous = ambiguousRelation.value
  if (draftSelection) {
    draftSelection.value = id && !ambiguous && which !== 'struct'
      ? { kind: which === 'entity' ? 'draft_entity' : 'draft_relation', id }
      : undefined
  }
  if (route.name === 'CognitiveOntologyDesign') {
    const location = { name: route.name, query: {
      ...route.query, add: undefined, property: undefined, edit: undefined, manageInterfaces: undefined,
      focusProperty: which === 'entity' && id && id === route.query.copilotEntity ? route.query.focusProperty : undefined,
      category: which, modelBase: draft.value?.base, copilotEntity: which === 'entity' ? id : undefined,
      copilotRelation: which === 'relation' && !ambiguous ? id : undefined,
      struct: which === 'struct' ? id : undefined
    } }
    void router[history](location)
  }
}

function routeSelection() {
  const { copilotEntity, copilotRelation, struct } = route.query
  const which = definitionCategory(route.query)
  return { which, id: which === 'struct' ? struct : which === 'entity' ? copilotEntity : copilotRelation }
}

watch(() => route.query, (query, previous) => {
  if (route.name !== 'CognitiveOntologyDesign' || !draft.value) return
  if (reviewing.value) {
    editor.value = null
    if (draftSelection) draftSelection.value = undefined
    return
  }
  const { which, id } = routeSelection()
  const request = query.add || query.edit || query.property || query.manageInterfaces
  const currentId = ambiguousRelation.value ? undefined : selected.value?.key
  const sameVersioning = (query.category === 'versions') === (previous.category === 'versions')
  const prevRel = typeof previous.release === 'string' ? previous.release.trim() : ''
  const nextRel = typeof query.release === 'string' ? query.release.trim() : ''
  if (prevRel !== nextRel) {
    void load(false)
    return
  }
  if (!(import.meta.env.DEV && previous.review) && !request && sameVersioning && (!query.modelBase || query.modelBase === draft.value.base) && which === kind.value && id === currentId) return
  editor.value = null
  showRouteSelection(true)
})

// A legacy deep link can resolve to this same mounted view. Consume the
// requested action once and keep only the selected definition in the URL.
function showRouteSelection(openRequested: boolean) {
  const { add, edit, property, manageInterfaces, modelBase } = route.query
  const { which, id } = routeSelection()
  if (route.query.category === 'versions' && !id) {
    selected.value = undefined
    selectionNotice.value = ''
    if (draftSelection) draftSelection.value = undefined
    return
  }
  if (!releaseQuery.value && modelBase && modelBase !== draft.value?.base) {
    setSelection(which, undefined, '生效本体已切换，请在当前目录中重新选择定义。')
    return
  }
  if (Array.isArray(id)) {
    setSelection(which, undefined, selectionNotice.value || '请在当前目录中重新选择定义。')
    return
  }
  select(which, typeof id === 'string' ? id : undefined)
  if (!openRequested || !draft.value?.can_write || selectionNotice.value) return
  if (manageInterfaces) {
    openInterfaceModal(entity.value ? 'bind' : 'catalog')
    return
  }
  if (add === 'entity' || add === 'relation' || (add === 'struct' && draft.value.structs.length)) create(add)
  if (add === 'property' && id && entity.value?.key === id) create('property')
  if (edit === 'entity' && id && entity.value?.key === id) editSelected()
  if (property && entity.value) {
    const p = entity.value.properties.find(p => p.key === property)
    if (p) editProperty(p)
    else message.warning('草稿中未找到这条属性。')
  }
}

function create(which: Kind) {
  chooseFirst.value = false
  if (which === 'property' && !entity.value) return
  const fields = { action: 'create' as const, key: '', label: '', description: '' }
  if (which === 'entity') {
    editor.value = { ...fields, kind: which, primary_key: 'id', primary_type: 'string' }
  } else if (which === 'property') {
    editor.value = { ...fields, kind: which, owner: entity.value!.key, type: 'string', required: false }
  } else if (which === 'struct') {
    editor.value = { ...fields, kind: which, fields: [{ key: '', type: 'string', required: false, description: '' }] }
  } else {
    if (!canCreateRelation.value) {
      message.warning(upgradeNotice)
      return
    }
    if (!draft.value?.entities.length) {
      message.warning('请先创建一个对象。')
      return
    }
    editor.value = { ...fields, kind: which, source: entity.value?.key || '', target: '', cardinality: '' }
  }
}

const chooseFirst = ref(false)
function editSelected(method = false) {
  chooseFirst.value = method
  const current = selected.value
  if (!current) return
  const fields = { action: 'update' as const, key: current.key, label: current.label, description: current.description }
  if (struct.value) {
    editor.value = { ...fields, kind: 'struct', fields: struct.value.fields.map(f => ({ ...f })) }
    return
  }
  const r = relation.value
  editor.value = r ? { ...fields, kind: 'relation', source: r.source, target: r.target, cardinality: r.cardinality }
    : { ...fields, kind: 'entity' }
}

function editProperty(p: DesignProperty) {
  editor.value = { action: 'update', kind: 'property', owner: entity.value!.key, key: p.key, type: p.type,
    label: p.label, struct_ref: p.struct_ref, term_ref: p.term_ref,
    required: p.required, description: p.description }
}

function openInterfaceModal(mode: 'bind' | 'catalog' | 'define', interfaceKey?: string) {
  interfaceModal.value = { mode, interfaceKey }
}

function unbindInterface(impl: EntityInterfaceBinding) {
  if (!entity.value) return
  editor.value = { action: 'delete', kind: 'entity_interface', owner: entity.value.key, key: impl.key, label: impl.label }
}

function remove(which: Kind, item: Definition) {
  editor.value = { action: 'delete', kind: which, key: item.key, label: item.label,
    owner: which === 'property' ? entity.value?.key : undefined }
}

// Keep the editor mounted. Only a deliberate second save may submit the retained inputs.
function onReviewed(next: OntologyDraft) {
  draft.value = next
  if (selected.value) select(kind.value, selected.value.key)
}

function onSaved(next: OntologyDraft, change: Command) {
  draft.value = next
  editor.value = null
  showChanges.value = false
  const reset = change.action === 'reset'
  if (reset) select(kind.value, selected.value?.key)
  else if (change.kind === 'property' || change.kind === 'entity_interface') {
    select('entity', change.owner)
    if (change.kind === 'property' && entity.value?.properties.some(p => p.key === change.key && p.type === 'struct')) expandedProperty.value = change.key
  }
  else if (change.kind === 'interface' || change.kind === 'action' || change.kind === 'journey' || change.kind === 'blueprint') {
    select(kind.value, selected.value?.key)
  }
  else if (change.action === 'delete') setSelection(change.kind, undefined, '已从共享草稿删除该定义。请在目录中重新选择。')
  else {
    if (change.kind === 'relation' && hasFilters.value && !visible.value.some(r => r.key === change.key)) clearLinkFilters()
    select(change.kind, change.key)
    if (change.action === 'create' && change.kind === 'entity') {
      expandedProperty.value = entity.value?.properties.find(p => p.type === 'struct')?.key
    }
  }
  message.success((reset ? '共享草稿已重置' : '共享草稿已保存') + ' · 修订 ' + next.revision)
}

function goToVersioning() {
  void router.push({
    name: 'CognitiveOntologyDesign',
    query: {
      ...workspaceQuery(route.query),
      category: 'versions',
      ...(releaseQuery.value ? { release: releaseQuery.value } : draft.value?.base ? { modelBase: draft.value.base } : {}),
    },
  })
}

function switchReleaseView(digest: string) {
  const nextQuery: Record<string, string | undefined> = {
    ...workspaceQuery(route.query),
    category: typeof route.query.category === 'string' ? route.query.category : kind.value,
    release: digest || undefined,
  }
  void router.push({ name: 'CognitiveOntologyDesign', query: nextQuery })
}

async function refreshReleasesMeta() {
  try {
    const relRes = await listOntologyReleases()
    releases.value = relRes.items
    canPublishLive.value = relRes.can_publish
    syncVersionBarState(draft.value, relRes.items, relRes.draft_dirty, relRes.draft_revision)
  } catch {
    // Keep existing snapshot fallback if older backend
  }
}

async function openEntityVersioning(entityKey: string) {
  openDefinition('entity', entityKey)
  await nextTick()
  entityTab.value = 'versioning'
}

function onVersioningUpdated(next: OntologyDraft, summary: string) {
  draft.value = next
  syncVersionBarState(next)
  if (selected.value) select(kind.value, selected.value.key)
  message.success(summary)
}

function onPublished(next: PublishOntologyResponse) {
  publishingDraft.value = false
  showChanges.value = false
  filters.base = next.base
  draft.value = next
  void refreshReleasesMeta()
  if (route.query.category === 'versions') {
    void router.replace({
      name: 'CognitiveOntologyDesign',
      query: { ...workspaceQuery(route.query), category: 'versions', modelBase: next.base },
    })
  } else {
    select(kind.value, selected.value?.key)
  }
  const viewNote = next.migrated_views ? `（已延续 ${next.migrated_views} 张兼容视图）` : ''
  message.success(`已发布并落库本体快照 v${next.version} · 基线 ${next.base.slice(0, 8)}${viewNote}`)
}

function onRolledBack(next: RollbackOntologyResponse) {
  showChanges.value = false
  filters.base = next.base
  draft.value = next
  void refreshReleasesMeta()
  void router.replace({
    name: 'CognitiveOntologyDesign',
    query: { ...workspaceQuery(route.query), category: 'versions', modelBase: next.base },
  })
  message.success(`已安全向前回滚并发布快照 v${next.version}（恢复自 v${next.release.rollback_target}）`)
}

async function load(openRequested = false) {
  if (loading.value) return
  loading.value = true
  editor.value = null
  showChanges.value = false
  error.value = ''
  draft.value = undefined
  selected.value = undefined
  lastRow = undefined
  if (draftSelection) draftSelection.value = undefined
  try {
    const [doc, relRes] = await Promise.all([
      getOntologyDraft(releaseQuery.value || undefined),
      listOntologyReleases().catch(() => null),
    ])
    if (!active || route.name !== 'CognitiveOntologyDesign') return
    if (relRes) {
      releases.value = relRes.items
      canPublishLive.value = relRes.can_publish
    }
    if (filters.base !== doc.base) Object.assign(filters, emptyCatalogFilters(doc.base))
    draft.value = doc
    if (relRes) {
      syncVersionBarState(doc, relRes.items, relRes.draft_dirty, relRes.draft_revision)
    }
    if (!reviewing.value) showRouteSelection(openRequested)
  } catch (reason) {
    error.value = reason instanceof DesignError && reason.status === 404
      ? '未找到生效本体。请确认服务已加载本体，再刷新以创建或编辑共享草稿。'
      : reason instanceof Error ? reason.message : '无法读取本体定义。'
  } finally {
    loading.value = false
  }
}

async function download() {
  if (!draft.value || downloading.value) return
  downloading.value = true
  try {
    await downloadOntologyDraft(draft.value)
  } catch (reason) {
    message.error(reason instanceof Error ? reason.message : '导出失败，请稍后重试。')
  } finally {
    downloading.value = false
  }
}

onMounted(() => load(true))
</script>

<style scoped>
.flat-banner {
  margin: 0;
  padding: 10px 20px;
  border-bottom: 1px solid #e5e9f0;
  font-size: 12.5px;
}
.flat-banner.warn { color: #b91c1c; background: rgba(254, 242, 242, 0.7); }
.release-time-banner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px 14px;
  background: rgba(245, 158, 11, 0.12);
  color: #92400e;
}
html[data-theme="dark"] .release-time-banner {
  background: rgba(245, 158, 11, 0.18);
  color: #fcd34d;
}
.release-banner-text {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px 12px;
}
.changes-strip { display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: 8px; }
.changes-chips { display: flex; align-items: center; flex-wrap: wrap; gap: 6px; }
.review-strip { display: grid; gap: 8px; }
.review-head { display: flex; align-items: center; justify-content: space-between; }
.review-rows { display: grid; gap: 6px; }
.inline-endpoint { display: inline-flex; align-items: center; gap: 6px; }
.col-right { text-align: right; white-space: nowrap; }
.row-actions { display: inline-flex; align-items: center; gap: 6px; }
.sub-filter-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px 14px;
  padding: 10px 20px;
  border-bottom: 1px solid #e5e9f0;
}
.sub-filter-left { display: flex; align-items: center; flex-wrap: wrap; gap: 10px; }
.prop-desc-line { margin: 2px 0 0; font-size: 11.5px; color: var(--muted); }
.flat-desc-block { display: grid; gap: 6px; padding: 14px 16px; border: 1px solid #e5e9f0; border-radius: 6px; }
.studio {
  --paper: #f3f5f8;
  --panel: #ffffff;
  --paper-2: #f7f9fc;
  --ink: #18263b;
  --muted: #54667a;
  --line: #dee4eb;
  --danger: #b63737;
  --blue: #225bda;
  --accent-soft: color-mix(in srgb, var(--blue) 10%, var(--panel));
  container-type: inline-size;
  box-sizing: border-box;
  display: flex;
  flex-direction: column;
  min-height: var(--app-content-height, 100vh);
  padding: clamp(12px, 1.8vw, 24px);
  background: var(--paper);
  color: var(--ink);
  font: 13px/1.5 -apple-system, BlinkMacSystemFont, 'PingFang SC', sans-serif;
  font-variant-numeric: tabular-nums;
}
html[data-theme="dark"] .studio {
  --muted: #a3b2c7;
  --danger: #ff9b97;
  --blue: #8cb4ff;
  --paper: #111827;
  --panel: #1b2433;
  --paper-2: #151e2c;
  --ink: #e6edf6;
  --line: #313e52;
  --accent-soft: #213656;
  color-scheme: dark;
}
h1,h2,h3,p { margin: 0; }
h1 { font-size: 18px; font-weight: 680; }
h2 { font-size: 18px; margin: 3px 0 2px; font-weight: 660; }
h3 { font-size: 14px; font-weight: 650; }
h3 span, .tabs b { margin-left: 5px; font-weight: 500; font-size: 12px; color: var(--muted); }
.bar, .row, .toolbar, .title, .status, .section-head, .changes { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; }
.bar, .status, .row, .section-head { justify-content: space-between; }
.crumb, .status, .muted, .empty, small { font-size: 12px; color: var(--muted); }
.crumb { overflow-wrap: anywhere; }
.crumb span { margin-left: 5px; }
.status { margin: 8px 0 12px; min-height: 26px; }
.status b { color: var(--ink); }
code { font: 12px/1.55 ui-monospace, SFMono-Regular, Consolas, monospace; color: var(--muted); overflow-wrap: anywhere; }
.badge { display: inline-flex; align-items: center; padding: 2px 7px; border-radius: 5px; color: var(--muted); background: var(--paper-2); border: 1px solid var(--line); font-size: 11.5px; }
.changed { color: var(--blue); background: var(--accent-soft); border-color: transparent; font-weight: 600; }
.ref-badge { margin-left: 5px; color: #0f766e; background: color-mix(in srgb, #0d9488 12%, var(--panel)); border-color: transparent; }
html[data-theme="dark"] .ref-badge { color: #5eead4; }
button, input, select { font: inherit; line-height: 1.45; border: 1px solid var(--line); border-radius: 6px; padding: 6px 12px; background: var(--panel); color: var(--ink); }
button { cursor: pointer; font-size: 12.5px; font-weight: 550; }
button:hover:not(:disabled) { color: var(--blue); border-color: var(--blue); }
:focus-visible { outline: 2px solid var(--blue); outline-offset: -2px; }
button:disabled { cursor: default; }
.primary, button.primary:hover { border-color: var(--blue); color: #fff; background: var(--blue); }
button.primary:hover:not(:disabled) { filter: brightness(0.94); color: #fff; }
.text { border: 0; color: var(--blue); padding: 4px 5px; background: transparent; }
.text:hover { text-decoration: underline; }
.red, .red:hover:not(:disabled) { color: var(--danger); }
.notice,.changes { margin: 10px 0; padding: 10px 14px; border: 1px solid var(--line); background: var(--panel); border-radius: 8px; font-size: 12.5px; }
.warn { color: var(--danger); }
.changes span { background: var(--paper-2); border-radius: 5px; padding: 3px 7px; overflow-wrap: anywhere; }
.overview { font-size: 12.5px; color: var(--blue); text-decoration: none; padding: 5px 6px; border-radius: 5px; }
.overview:hover { background: var(--accent-soft); text-decoration: none; }
.back { font-size: 13.5px; padding-left: 0; font-weight: 600; }
.workspace { flex: 1; display: flex; flex-direction: column; min-height: 0; }
.catalog-split { flex: 1; display: grid; grid-template-columns: minmax(0, 1fr); gap: 14px; min-height: 0; }
@container (min-width: 1020px) {
  .catalog-split { grid-template-columns: minmax(0, 1fr) 332px; }
}
.catalog, .details { min-width: 0; background: var(--panel); border: 1px solid var(--line); border-radius: 10px; overflow: hidden; display: flex; flex-direction: column; flex: 1; }
.items { display: flex; flex-direction: column; flex: 1; }
.catalog-pager-pin { margin-top: auto; border-top: 1px solid var(--line); background: var(--paper-2); }
.catalog-metrics {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px 10px;
  padding: 8px 16px;
  border-bottom: 1px solid var(--line);
  background: var(--paper-2);
}
.metric-pill {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 2px 9px;
  border-radius: 6px;
  border: 1px solid var(--line);
  background: var(--panel);
  font-size: 11.5px;
  color: var(--muted);
}
.metric-pill b { color: var(--ink); font-weight: 650; }
button.item.previewed:not(:disabled) {
  background: color-mix(in srgb, var(--blue) 6%, var(--panel));
}
.catalog-aside {
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-width: 0;
}
.aside-card {
  display: flex;
  flex-direction: column;
  gap: 11px;
  padding: 15px 16px;
  background: var(--panel);
  border: 1px solid var(--line);
  border-radius: 10px;
}
.inspector-card { flex: 1; }
.aside-head { display: flex; align-items: center; gap: 10px; min-width: 0; }
.aside-head-text { min-width: 0; }
.aside-head-text h3 { font-size: 14.5px; font-weight: 670; color: var(--ink); }
.aside-head-text code { display: block; font-size: 11.5px; }
.aside-desc {
  font-size: 12px;
  color: var(--muted);
  line-height: 1.48;
  display: -webkit-box;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
.aside-kv-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 7px;
}
.kv-cell {
  display: grid;
  gap: 2px;
  padding: 7px 9px;
  border-radius: 7px;
  border: 1px solid var(--line);
  background: var(--paper-2);
}
.kv-cell span { font-size: 11px; color: var(--muted); }
.kv-cell b, .kv-cell code { font-size: 12px; color: var(--ink); font-weight: 620; }
.aside-sublist, .aside-usages { display: grid; gap: 7px; }
.sublist-bar { display: flex; align-items: center; justify-content: space-between; gap: 8px; font-size: 12px; }
.sublist-bar span { color: var(--muted); font-size: 11.5px; }
.prop-preview-list { display: grid; gap: 5px; }
.prop-preview-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 5px 8px;
  border-radius: 6px;
  border: 1px solid var(--line);
  background: var(--paper-2);
  font-size: 12px;
}
.p-name { display: inline-flex; align-items: baseline; gap: 5px; min-width: 0; }
.p-name b { font-weight: 600; color: var(--ink); }
.p-name code { font-size: 11px; }
.p-meta { display: inline-flex; align-items: center; gap: 5px; flex: none; }
.mini-tag {
  font-style: normal;
  font-size: 10.5px;
  font-weight: 640;
  padding: 1px 5px;
  border-radius: 4px;
}
.mini-tag.pk { background: var(--accent-soft); color: var(--blue); }
.mini-tag.req { background: rgba(154, 52, 18, 0.12); color: #9a3412; }
html[data-theme="dark"] .mini-tag.req { background: rgba(249, 115, 22, 0.2); color: #fdba74; }
.more-hint { color: var(--muted); font-size: 11.5px; }
.usage-chips { display: flex; flex-wrap: wrap; gap: 5px; }
.usage-pill {
  padding: 2px 7px;
  border-radius: 5px;
  border: 1px solid var(--line);
  background: var(--paper-2);
  font-size: 11.5px;
  color: var(--ink);
}
.aside-actions {
  margin-top: auto;
  padding-top: 6px;
  display: flex;
  flex-wrap: wrap;
  gap: 7px;
}
.aside-btn {
  flex: 1 1 auto;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  padding: 7px 11px;
  border-radius: 7px;
  border: 1px solid var(--line);
  background: var(--paper-2);
  color: var(--ink);
  text-decoration: none;
  font-size: 12px;
  font-weight: 600;
}
.aside-btn:hover { border-color: var(--blue); color: var(--blue); }
.aside-btn.primary { background: var(--blue); border-color: var(--blue); color: #fff; }
.aside-btn.primary:hover { filter: brightness(0.95); color: #fff; }
.hint-list { display: grid; gap: 6px; }
.hint-row {
  display: grid;
  gap: 2px;
  text-align: left;
  padding: 8px 10px;
  border-radius: 7px;
  border: 1px solid var(--line);
  background: var(--paper-2);
}
.hint-title { font-size: 12px; font-weight: 620; color: var(--ink); }
.empty { flex: 1; display: flex; flex-direction: column; align-items: center; justify-content: center; text-align: center; padding: 32px 14px; }
.catalog-bar { display: flex; align-items: center; justify-content: space-between; gap: 10px; padding: 10px 16px; border-bottom: 1px solid var(--line); }
.catalog-search { position: relative; display: flex; align-items: center; width: min(380px, 74%); }
.catalog-search svg { position: absolute; left: 11px; width: 16px; height: 16px; stroke: var(--muted); fill: none; stroke-width: 1.85; pointer-events: none; }
.catalog-search input { font-size: 13px; height: 38px; padding: 0 11px 0 34px; width: 100%; min-width: 0; box-sizing: border-box; border-radius: 6px; }
.catalog-search input:focus { border-color: var(--blue); outline: 0; }
.catalog .notice { margin: 10px 16px; }
.item, .columns { display: grid; grid-template-columns: minmax(0, 2.1fr) minmax(0, 1.35fr) minmax(80px, .8fr) minmax(80px, .8fr) 16px; gap: 14px; padding: 9px 18px; align-items: center; color: var(--muted); }
.columns { background: var(--paper-2); font-size: 11.5px; font-weight: 600; }
.item { text-align: left; width: 100%; min-height: 58px; font-weight: 400; border: 0; border-radius: 0; border-top: 1px solid var(--line); overflow-wrap: anywhere; transition: background-color 0.12s ease; }
button.item:hover:not(:disabled) { background: var(--accent-soft); color: var(--muted); border-color: var(--line); box-shadow: inset 3px 0 var(--blue); }
button.item:focus-visible { box-shadow: inset 3px 0 var(--blue); }
.name { display: flex; align-items: center; gap: 10px; min-width: 0; }
.name-text { min-width: 0; }
.name strong { color: var(--ink); font-size: 13.5px; font-weight: 640; }
.name .badge { padding: 1px 5px; margin-left: 7px; }
.item:hover strong, .item:focus-visible strong { color: var(--blue); }
.from, .to { display: inline-flex; align-items: center; gap: 6px; min-width: 0; color: var(--ink); }
.arrow-icon { width: 15px; height: 15px; fill: none; stroke: currentColor; stroke-width: 1.6; }
.summary h2:focus { outline: 0; }
.name-text code, td:first-child code { display: block; margin-top: 1px; }
.summary { padding: 18px 20px; border-bottom: 1px solid var(--line); overflow-wrap: anywhere; }
.details.entity-details-shell {
  background: color-mix(in srgb, var(--panel) 96%, var(--paper) 4%);
  border-radius: 12px;
}
.summary.entity-summary {
  margin: 14px 18px 10px;
  padding: 16px 20px;
  border: 1px solid var(--line);
  border-radius: 13px;
  background: var(--panel);
  box-shadow: 0 2px 10px rgba(15, 23, 42, 0.025);
}
.detail-identity { display: flex; align-items: center; gap: 13px; min-width: 0; }
.detail-identity :deep(.onto-ico) { border-radius: 11px; }
.detail-title-row { display: flex; align-items: center; flex-wrap: wrap; gap: 6px 10px; margin-top: 2px; }
.type-tag {
  display: inline-block;
  padding: 2px 9px;
  border-radius: 6px;
  border: 1px solid color-mix(in srgb, var(--hue, var(--blue)) 20%, var(--line));
  background: color-mix(in srgb, var(--hue, var(--blue)) 8%, var(--panel));
  color: var(--muted);
  font-size: 12.5px;
  font-weight: 560;
}
.description { white-space: pre-line; margin: 9px 0 0; color: var(--muted); font-size: 13px; }
.identity { display: flex; align-items: center; flex-wrap: wrap; gap: 8px 14px; font-size: 12.5px; margin-top: 10px; }
.id-item { display: inline-flex; align-items: center; gap: 6px; }
.id-stats { color: var(--muted); font-size: 12px; }
.id-stats b { color: var(--ink); font-weight: 640; }
.identity code { color: var(--blue); background: var(--accent-soft); padding: 2px 8px; border-radius: 6px; font-weight: 600; }
.pk-pill {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 2px 8px;
  border-radius: 6px;
  background: var(--accent-soft);
  color: var(--blue);
  font-weight: 620;
}
.pk-pill svg, .pk-constraint svg {
  width: 12px;
  height: 12px;
  fill: none;
  stroke: currentColor;
  stroke-width: 1.65;
  flex: none;
}
.cat-metric { color: var(--ink); font-size: 12.5px; }
.count-pill {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 22px;
  padding: 1px 7px;
  border-radius: 999px;
  border: 1px solid var(--line);
  background: var(--paper-2);
  color: var(--muted);
  font-size: 11.5px;
  font-weight: 600;
}
.section-head { padding: 12px 20px; }
.prop-head { padding: 8px 18px 10px; gap: 10px 16px; }
.prop-head-left, .prop-head-right { display: flex; align-items: center; flex-wrap: wrap; gap: 8px 10px; }
.prop-filters { display: inline-flex; align-items: center; flex-wrap: wrap; gap: 5px; }
.prop-filters button {
  padding: 3px 10px;
  border-radius: 999px;
  border: 1px solid transparent;
  background: var(--paper-2);
  color: var(--muted);
  font-size: 11.5px;
  font-weight: 560;
}
.prop-filters button:hover { color: var(--blue); border-color: color-mix(in srgb, var(--blue) 26%, transparent); }
.prop-filters button.active {
  background: var(--accent-soft);
  color: var(--blue);
  border-color: color-mix(in srgb, var(--blue) 28%, transparent);
  font-weight: 650;
}
.prop-search {
  position: relative;
  display: inline-flex;
  align-items: center;
}
.prop-search svg {
  position: absolute;
  left: 9px;
  width: 13.5px;
  height: 13.5px;
  stroke: var(--muted);
  fill: none;
  stroke-width: 1.85;
  pointer-events: none;
}
.prop-search input {
  height: 32px;
  width: 186px;
  padding: 0 10px 0 28px;
  border-radius: 7px;
  font-size: 12px;
  background: var(--panel);
}
.prop-search input:focus { border-color: var(--blue); outline: 0; }
.add-prop-btn { height: 32px; padding: 0 13px; border-radius: 7px; font-size: 12.5px; font-weight: 620; }
.table-wrap { overflow-x: auto; border-bottom: 1px solid var(--line); }
.entity-table-wrap {
  margin: 0 18px 8px;
  border: 1px solid var(--line);
  border-radius: 12px;
  background: var(--panel);
}
table { width: 100%; border-collapse: collapse; text-align: left; font-size: 13px; }
th, td { padding: 9.5px 9px; vertical-align: middle; border-top: 1px solid var(--line); white-space: nowrap; }
.entity-table-wrap thead tr th { border-top: 0; }
th { font-weight: 600; background: var(--paper-2); color: var(--muted); font-size: 11.5px; padding-block: 8px; }
th:first-child,td:first-child { padding-left: 16px; }
td:first-child { white-space: normal; min-width: 164px; overflow-wrap: break-word; }
.oma-name-stack code { white-space: nowrap; overflow-wrap: normal; }
td:first-child code.pk-code { color: var(--blue); font-weight: 620; }
td p { font-size: 12px; color: var(--muted); margin-top: 3px; }
th:last-child,td:last-child { text-align: right; padding-right: 18px; }
.type-pill {
  display: inline-block;
  padding: 2px 8px;
  border-radius: 6px;
  border: 1px solid var(--line);
  background: var(--paper-2);
  color: var(--ink);
  font-size: 11.5px;
  font-weight: 560;
}
.pk-constraint {
  gap: 4px;
  border-radius: 999px;
  padding: 2px 9px;
  background: var(--accent-soft);
  border-color: color-mix(in srgb, var(--blue) 28%, transparent);
  color: var(--blue);
  font-weight: 640;
}
.req-constraint {
  border-radius: 999px;
  padding: 2px 9px;
  background: #9a3412;
  border-color: #9a3412;
  color: #fff;
  font-weight: 640;
}
html[data-theme="dark"] .req-constraint {
  background: rgba(249, 115, 22, 0.22);
  border-color: rgba(249, 115, 22, 0.45);
  color: #fdba74;
}
.opt-constraint {
  border-radius: 999px;
  padding: 2px 9px;
  color: var(--muted);
}
.mat-chips { display: inline-flex; align-items: center; flex-wrap: wrap; gap: 4px; }
.mat-chip {
  padding: 1px 6px;
  border-radius: 5px;
  background: var(--paper-2);
  border: 1px solid var(--line);
  color: var(--ink);
  font-size: 11px;
  font-weight: 560;
}
.struct-toggle { display: inline-flex; align-items: center; gap: 3px; font-family: ui-monospace, SFMono-Regular, Consolas, monospace; }
.struct-toggle[aria-expanded="true"] svg { transform: rotate(90deg); }
.struct-row { scroll-margin-block: 16px; }
.struct-row td { border-top: 0; padding-block: 0 14px; white-space: normal; text-align: left; }
.type-cell { display: inline-flex; align-items: center; gap: 6px; flex-wrap: wrap; }
.vt-chip {
  display: inline-flex;
  align-items: center;
  gap: 5px;
  padding: 2px 7px;
  border-radius: 5px;
  border: 1px solid var(--line);
  background: var(--paper-2);
  color: var(--ink);
  text-decoration: none;
  font-size: 11.5px;
  font-weight: 560;
}
.vt-chip:hover { border-color: var(--blue); color: var(--blue); }
.vt-chip small { color: var(--muted); font-weight: 450; }
.iface-bindings { display: grid; gap: 8px; padding: 0 18px 14px; border-bottom: 1px solid var(--line); }
.iface-card {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  padding: 11px 14px;
  border: 1px solid var(--line);
  border-radius: 10px;
  background: var(--panel);
}
.iface-card-main { display: flex; align-items: flex-start; gap: 10px; min-width: 0; }
.iface-card-body { display: grid; gap: 6px; min-width: 0; }
.iface-card-title { display: flex; align-items: center; gap: 6px; flex-wrap: wrap; }
.binding-pills { display: flex; flex-wrap: wrap; gap: 6px; }
.binding-pill {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 2px 8px;
  border-radius: 6px;
  border: 1px solid var(--line);
  background: var(--paper-2);
  font-size: 11.5px;
}
.iface-card-actions { display: flex; flex-wrap: wrap; gap: 6px; flex: none; }
.linked { display: grid; padding: 0 18px 16px; gap: 8px; }
.linked button { font-weight: 400; text-align: left; display: flex; align-items: center; gap: 8px; justify-content: space-between; overflow-wrap: anywhere; padding: 10px 14px; border-radius: 10px; background: var(--panel); }
.linked button:hover { background: var(--accent-soft); border-color: var(--blue); }
.rel-title, .rel-ends { display: inline-flex; align-items: center; gap: 7px; flex-wrap: wrap; }
.linked span.rel-ends { font-size: 12px; color: var(--muted); }
.rel-card-pill {
  padding: 1px 7px;
  border-radius: 999px;
  background: var(--accent-soft);
  color: var(--blue);
  font-size: 11px;
  font-weight: 620;
}
.rel-carrier-pill {
  padding: 1px 6px;
  border-radius: 5px;
  border: 1px solid var(--line);
  background: var(--paper-2);
  font-size: 11px;
}
.empty { text-align: center; padding: 28px 12px; }
.relations .catalog-bar { flex-wrap: wrap; justify-content: flex-start; gap: 8px; }
.relations .catalog-search { flex: 1 1 220px; max-width: 420px; min-width: 0; }
.relations select { padding: 6px 8px; font-size: 12.5px; height: 38px; max-width: 146px; }
.relations .catalog-bar select:has(option:not([value=""]):checked) { border-color: var(--blue); color: var(--blue); }
.relations .catalog-bar .muted { margin-left: auto; }
.quantities { display: flex; align-items: center; flex-wrap: wrap; gap: 5px; padding: 8px 16px; font-size: 12px; color: var(--muted); border-bottom: 1px solid var(--line); }
.quantities span { margin-right: 4px; }
.quantities button { padding: 4px 8px; border-radius: 5px; font-size: 12px; }
.quantities small { margin-left: 4px; font-size: 11.5px; }
.quantities [aria-pressed=true] { background: var(--accent-soft); color: var(--blue); border-color: color-mix(in srgb, var(--blue) 28%, transparent); font-weight: 600; }
.quantities [aria-pressed=true] small { color: inherit; }
button.primary:disabled, button.text:disabled { opacity: .6; }
.relations .name-text code { font-size: 11px; }
.method { display: grid; gap: 1px; min-width: 0; }
.method-sub { font-size: 11px; color: var(--muted); font-family: ui-monospace, SFMono-Regular, Consolas, monospace; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.multiplicity { font-weight: 600; color: var(--blue); font-variant-numeric: tabular-nums; }
.review { border-bottom: 1px solid var(--line); padding: 14px 18px; max-height: 42dvh; overflow: auto; font-size: 12.5px; }
.review header { display: flex; align-items: center; justify-content: space-between; }
.review p { color: var(--muted); }
.review-item { display: flex; flex-wrap: wrap; width: 100%; gap: 6px 14px; text-align: left; border: none; border-top: 1px solid var(--line); border-radius: 0; }
.review-item > :first-child, .link-state.edited { color: var(--blue); }
.relations .item, .relations .columns {
  grid-template-columns: minmax(148px,1.4fr) minmax(130px,1.4fr) minmax(80px,.76fr) minmax(130px,1.35fr) minmax(76px,.76fr) minmax(64px,.6fr) 12px;
  column-gap: 12px;
}
@container (max-width: 824px) {
  .relations .catalog-search { flex-basis: 100%; max-width: none; }
  .relations .columns { display: none; }
  .relations .item { grid-template-columns: 1fr 90px 1fr 12px; gap: 8px; padding: 12px 14px; }
  .relations .name, .relations .method, .relations .link-state, .relations .arrow-icon { grid-row: 1; }
  .relations .method { grid-column: 2; }
  .relations .link-state { grid-column: 3; }
  .relations .arrow-icon { grid-column: 4; }
  .relations .from::before { content: "起点 · "; }
  .relations .to::before { content: "终点 · "; }
}
@container (max-width: 539px) {
  .quantities { padding-inline: 14px; }
  .quantities span { width: 100%; }
  .quantities button { font-size: 12px; padding: 5px 7px; }
  .relations select { flex: 1 0 45%; min-width: 0; max-width: calc(50% - 4px); font-size: 12px; padding-inline: 4px; }
  .relations .item { display: flex; padding: 14px 32px 14px 14px; }
  .relations .from, .relations .to { width: 100%; }
  .relations .multiplicity { order: 1; }
  .relations .method, .relations .link-state { order: 2; }
}
@container (max-width: 710px) {
  .catalog-bar { padding: 12px 14px; }
  .bar .toolbar { gap: 6px; }
  .bar .toolbar button { padding-inline: 9px; }
  .item, .columns {
    grid-template-columns: minmax(0, 1.35fr) minmax(0, 1fr) 66px 70px 16px;
    gap: 10px;
    padding-inline: 14px;
  }
  .summary { padding: 16px; }
  .summary.entity-summary { margin: 10px 10px 8px; padding: 14px; }
  .entity-table-wrap { margin-inline: 10px; }
  .prop-head { padding-inline: 12px; }
  .prop-search, .prop-search input { width: 100%; }
  .prop-head-right { width: 100%; justify-content: space-between; }
  .section-head { padding: 12px 14px; }
  .iface-bindings, .linked { padding-inline: 12px; }
}
@container (max-width: 539px) {
  .columns { display: none; }
  .item { display: flex; flex-wrap: wrap; padding: 14px 34px 14px 14px; position: relative; gap: 6px 14px; font-size: 12px; }
  .name { width: 100%; }
  .arrow-icon { position: absolute; right: 12px; }
}
@container (max-width: 440px) {
  thead { position: absolute; clip-path: inset(50%); width: 1px; height: 1px; overflow: hidden; }
  table,tbody { display: block; }
  tr { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 12px; padding: 12px 14px; border-top: 1px solid var(--line); }
  td,td:first-child,td:last-child { border: 0; padding: 0; }
  td:first-child { flex-basis: 100%; }
  td:last-child { margin-left: auto; }
  .struct-row { border-top: 0; padding-top: 0; }
  .linked button { flex-wrap: wrap; }
}
</style>
